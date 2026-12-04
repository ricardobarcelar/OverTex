package core

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"overtex/internal/history"
	"overtex/internal/latex"
	"overtex/internal/snippets"
)

// BackupConfig: para onde copiar o projeto a cada versão salva (S29).
type BackupConfig struct {
	Folder   string    `json:"folder,omitempty"` // pasta sincronizada (Drive, Dropbox, OneDrive)
	Remote   string    `json:"remote,omitempty"` // repositório Git (https)
	HasToken bool      `json:"hasToken"`         // há token guardado (fora do projeto)
	Last     time.Time `json:"last,omitempty"`
	Error    string    `json:"error,omitempty"`
}

// keepZips: quantos zips manter na pasta de backup.
const keepZips = 10

var backupLocks sync.Map // projeto → *sync.Mutex

// configDir: OVERTEX_CONFIG ou ~/.config/overtex.
func configDir() string {
	if d := os.Getenv("OVERTEX_CONFIG"); d != "" {
		return d
	}
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "overtex")
	}
	return filepath.Join(os.TempDir(), "overtex")
}

// tokens: URL do remoto → token, em backup.json (0600), nunca no projeto.
func readTokens() map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(filepath.Join(configDir(), "backup.json")); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func saveToken(remote, token string) error {
	m := readTokens()
	m[remote] = token
	if err := os.MkdirAll(configDir(), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(filepath.Join(configDir(), "backup.json"), b, 0o600)
}

// Backup devolve a configuração de backup (vazia = desligado).
func (s *Service) Backup(project string) (BackupConfig, error) {
	info, err := s.readMeta(project)
	if err != nil || info.Backup == nil {
		return BackupConfig{}, err
	}
	b := *info.Backup
	b.HasToken = b.Remote != "" && readTokens()[b.Remote] != ""
	return b, nil
}

// SetBackup configura pasta e/ou remoto; token vazio mantém o guardado. Os
// dois vazios desligam o backup.
func (s *Service) SetBackup(project, folder, remote, token string) (BackupConfig, error) {
	info, err := s.readMeta(project)
	if err != nil {
		return BackupConfig{}, err
	}
	folder, remote = strings.TrimSpace(folder), strings.TrimSpace(remote)
	if folder != "" {
		if !filepath.IsAbs(folder) {
			return BackupConfig{}, errors.New("escolha a pasta de backup (caminho completo)")
		}
		if st, err := os.Stat(folder); err != nil || !st.IsDir() {
			return BackupConfig{}, fmt.Errorf("pasta não encontrada: %s", folder)
		}
	}
	if remote != "" && !strings.HasPrefix(remote, "https://") && !strings.HasPrefix(remote, "http://") && !filepath.IsAbs(remote) {
		return BackupConfig{}, errors.New("use o endereço https do repositório (ex.: https://github.com/voce/tese.git)")
	}
	if remote != "" && strings.TrimSpace(token) != "" {
		if err := saveToken(remote, strings.TrimSpace(token)); err != nil {
			return BackupConfig{}, err
		}
	}
	if folder == "" && remote == "" {
		info.Backup = nil
	} else {
		prev := BackupConfig{}
		if info.Backup != nil {
			prev = *info.Backup
		}
		info.Backup = &BackupConfig{Folder: folder, Remote: remote, Last: prev.Last}
	}
	if err := s.writeMeta(info); err != nil {
		return BackupConfig{}, err
	}
	return s.Backup(project)
}

// BackupNow salva uma versão e faz o backup já.
func (s *Service) BackupNow(project string) (BackupConfig, error) {
	if _, err := s.Snapshot(project, ""); err != nil {
		return BackupConfig{}, err
	}
	err := s.runBackup(project)
	b, _ := s.Backup(project)
	return b, err
}

// runBackup grava o zip na pasta e envia o histórico ao remoto.
func (s *Service) runBackup(project string) error {
	mu, _ := backupLocks.LoadOrStore(project, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()
	info, err := s.readMeta(project)
	if err != nil {
		return err
	}
	if info.Backup == nil {
		return errors.New("backup não configurado")
	}
	dir, err := s.projectDir(project)
	if err != nil {
		return err
	}
	var errs []string
	if f := info.Backup.Folder; f != "" {
		if err := zipBackup(dir, f, snippets.Slug(info.Name)); err != nil {
			errs = append(errs, "pasta: "+err.Error())
		}
	}
	if r := info.Backup.Remote; r != "" {
		if err := history.Push(dir, r, readTokens()[r]); err != nil {
			errs = append(errs, "repositório: "+err.Error())
		}
	}
	// relê: o metadado pode ter mudado durante o envio
	if cur, err := s.readMeta(project); err == nil && cur.Backup != nil {
		info = cur
	}
	info.Backup.Error = strings.Join(errs, "; ")
	if len(errs) == 0 {
		info.Backup.Last = time.Now()
	}
	_ = s.writeMeta(info)
	if len(errs) > 0 {
		return errors.New("backup falhou: " + info.Backup.Error)
	}
	return nil
}

// backupAfterSnapshot roda em segundo plano depois de cada versão salva.
func (s *Service) backupAfterSnapshot(project string) {
	if info, err := s.readMeta(project); err == nil && info.Backup != nil {
		go func() { _ = s.runBackup(project) }()
	}
}

// zipBackup grava <nome>-AAAAMMDD.zip em folder (um por dia) e mantém os 10 últimos.
func zipBackup(dir, folder, name string) error {
	if name == "" {
		name = "projeto"
	}
	dst := filepath.Join(folder, fmt.Sprintf("%s-%s.zip", name, time.Now().Format("20060102")))
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			if rel != "." && (d.Name() == ".git" || rel == latex.BuildDir) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".overtex-") {
			return nil // temporários (S26, S27)
		}
		w, err := zw.Create(filepath.ToSlash(filepath.Join(name, rel)))
		if err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(folder, name+"-????????.zip"))
	sort.Strings(old)
	for len(old) > keepZips {
		os.Remove(old[0])
		old = old[1:]
	}
	return nil
}
