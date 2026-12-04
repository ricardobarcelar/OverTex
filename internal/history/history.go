// Package history guarda versões de cada projeto num repositório git
// embutido (go-git; não precisa de git no sistema). Ver S10.
package history

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	git "github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	fdiff "github.com/go-git/go-git/v5/plumbing/format/diff"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
	"github.com/go-git/go-git/v5/plumbing/object"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
)

const (
	AutoMessage    = "Salvamento automático"
	InitialMessage = "Projeto criado"
	timeLayout     = "02/01/2006 15:04"
)

// Ignorados no histórico (saída de compilação e metadados do OverTex).
var ignored = []string{"build/", ".overtex.json", "*.aux", "*.log", "*.synctex.gz"}

// Version é uma versão salva.
type Version struct {
	ID      string    `json:"id"`
	Short   string    `json:"short"`
	Message string    `json:"message"`
	When    time.Time `json:"when"`
	Auto    bool      `json:"auto"`
}

// DiffLine é uma linha de diferença. Kind: add | del | ctx | sep (trecho omitido).
type DiffLine struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// FileDiff resume as mudanças de um arquivo numa versão.
type FileDiff struct {
	Path    string     `json:"path"`
	Status  string     `json:"status"` // added | modified | deleted
	Binary  bool       `json:"binary"`
	Added   int        `json:"added"`
	Removed int        `json:"removed"`
	Lines   []DiffLine `json:"lines"`
}

var (
	mu    sync.Mutex
	locks = map[string]*sync.Mutex{}
)

func lock(dir string) func() {
	mu.Lock()
	l, ok := locks[dir]
	if !ok {
		l = &sync.Mutex{}
		locks[dir] = l
	}
	mu.Unlock()
	l.Lock()
	return l.Unlock
}

func signature() *object.Signature {
	return &object.Signature{Name: "OverTex", Email: "overtex@localhost", When: time.Now()}
}

// open abre (ou cria) o repositório e garante a 1ª versão.
func open(dir string) (*git.Repository, *git.Worktree, error) {
	repo, err := git.PlainOpen(dir)
	if errors.Is(err, git.ErrRepositoryNotExists) {
		repo, err = git.PlainInit(dir, false)
	}
	if err != nil {
		return nil, nil, err
	}
	w, err := repo.Worktree()
	if err != nil {
		return nil, nil, err
	}
	for _, p := range ignored {
		w.Excludes = append(w.Excludes, gitignore.ParsePattern(p, nil))
	}
	if _, err := repo.Head(); errors.Is(err, plumbing.ErrReferenceNotFound) {
		if _, _, err := commitAll(w, InitialMessage); err != nil {
			return nil, nil, err
		}
	}
	return repo, w, nil
}

// commitAll registra tudo; created=false quando não havia mudanças.
func commitAll(w *git.Worktree, msg string) (plumbing.Hash, bool, error) {
	if err := w.AddWithOptions(&git.AddOptions{All: true}); err != nil {
		return plumbing.ZeroHash, false, err
	}
	st, err := w.Status()
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	changed := false
	for _, s := range st {
		if s.Staging != git.Unmodified && s.Staging != git.Untracked {
			changed = true
			break
		}
	}
	if !changed {
		return plumbing.ZeroHash, false, nil
	}
	h, err := w.Commit(msg, &git.CommitOptions{Author: signature()})
	return h, err == nil, err
}

// Init cria o repositório com a versão inicial.
func Init(dir string) error {
	defer lock(dir)()
	_, _, err := open(dir)
	return err
}

// Snapshot salva uma versão se houver mudanças. msg vazio = automática.
func Snapshot(dir, msg string) (Version, bool, error) {
	defer lock(dir)()
	return snapshot(dir, msg)
}

func snapshot(dir, msg string) (Version, bool, error) {
	repo, w, err := open(dir)
	if err != nil {
		return Version{}, false, err
	}
	msg = strings.TrimSpace(msg)
	if msg == "" {
		msg = AutoMessage
	}
	h, created, err := commitAll(w, msg)
	if err != nil || !created {
		return Version{}, false, err
	}
	c, err := repo.CommitObject(h)
	if err != nil {
		return Version{}, false, err
	}
	return toVersion(c), true, nil
}

func toVersion(c *object.Commit) Version {
	msg := strings.TrimSpace(c.Message)
	return Version{ID: c.Hash.String(), Short: c.Hash.String()[:7], Message: msg, When: c.Author.When, Auto: msg == AutoMessage}
}

// List devolve as versões, mais recentes primeiro.
func List(dir string) ([]Version, error) {
	defer lock(dir)()
	repo, _, err := open(dir)
	if err != nil {
		return nil, err
	}
	it, err := repo.Log(&git.LogOptions{})
	if err != nil {
		return nil, err
	}
	out := []Version{}
	err = it.ForEach(func(c *object.Commit) error {
		out = append(out, toVersion(c))
		return nil
	})
	return out, err
}

// Diff mostra o que mudou na versão id em relação à anterior.
func Diff(dir, id string) ([]FileDiff, error) {
	defer lock(dir)()
	repo, _, err := open(dir)
	if err != nil {
		return nil, err
	}
	c, err := repo.CommitObject(plumbing.NewHash(id))
	if err != nil {
		return nil, fmt.Errorf("versão não encontrada")
	}
	tree, err := c.Tree()
	if err != nil {
		return nil, err
	}
	var parentTree *object.Tree
	if c.NumParents() > 0 {
		p, err := c.Parent(0)
		if err != nil {
			return nil, err
		}
		if parentTree, err = p.Tree(); err != nil {
			return nil, err
		}
	}
	changes, err := object.DiffTree(parentTree, tree)
	if err != nil {
		return nil, err
	}
	patch, err := changes.Patch()
	if err != nil {
		return nil, err
	}
	out := []FileDiff{}
	for _, fp := range patch.FilePatches() {
		from, to := fp.Files()
		d := FileDiff{Status: "modified", Binary: fp.IsBinary()}
		switch {
		case from == nil:
			d.Status, d.Path = "added", to.Path()
		case to == nil:
			d.Status, d.Path = "deleted", from.Path()
		default:
			d.Path = to.Path()
		}
		if !d.Binary {
			d.Lines, d.Added, d.Removed = diffLines(fp.Chunks())
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// diffLines converte blocos em linhas, mantendo 3 linhas de contexto.
func diffLines(chunks []fdiff.Chunk) ([]DiffLine, int, int) {
	const ctx = 3
	var out []DiffLine
	add, del := 0, 0
	for i, ch := range chunks {
		lines := strings.Split(strings.TrimSuffix(ch.Content(), "\n"), "\n")
		switch ch.Type() {
		case fdiff.Add:
			for _, l := range lines {
				out = append(out, DiffLine{"add", l})
			}
			add += len(lines)
		case fdiff.Delete:
			for _, l := range lines {
				out = append(out, DiffLine{"del", l})
			}
			del += len(lines)
		default:
			first, last := i == 0, i == len(chunks)-1
			switch {
			case len(lines) <= 2*ctx && !first && !last:
				for _, l := range lines {
					out = append(out, DiffLine{"ctx", l})
				}
			default:
				if !first {
					for _, l := range lines[:min(ctx, len(lines))] {
						out = append(out, DiffLine{"ctx", l})
					}
				}
				if len(lines) > ctx || (first && len(lines) > ctx) {
					out = append(out, DiffLine{"sep", ""})
				}
				if !last {
					start := max(0, len(lines)-ctx)
					if !first {
						start = max(start, ctx)
					}
					for _, l := range lines[start:] {
						out = append(out, DiffLine{"ctx", l})
					}
				}
			}
		}
	}
	return out, add, del
}

func describe(c *object.Commit) string {
	return fmt.Sprintf("%s — %s", c.Author.When.Local().Format(timeLayout), strings.TrimSpace(c.Message))
}

// RestoreFile volta um arquivo ao conteúdo da versão id e cria nova versão.
func RestoreFile(dir, id, rel string) (Version, error) {
	defer lock(dir)()
	repo, _, err := open(dir)
	if err != nil {
		return Version{}, err
	}
	c, err := repo.CommitObject(plumbing.NewHash(id))
	if err != nil {
		return Version{}, fmt.Errorf("versão não encontrada")
	}
	f, err := c.File(rel)
	if err != nil {
		return Version{}, fmt.Errorf("o arquivo %q não existe nessa versão", rel)
	}
	content, err := f.Contents()
	if err != nil {
		return Version{}, err
	}
	snapshot(dir, "Antes de restaurar "+rel)
	if err := writeFile(dir, rel, content); err != nil {
		return Version{}, err
	}
	v, _, err := snapshot(dir, fmt.Sprintf("Restaurado %s (versão de %s)", rel, describe(c)))
	return v, err
}

// RestoreVersion volta o projeto inteiro à versão id e cria nova versão.
func RestoreVersion(dir, id string) (Version, error) {
	defer lock(dir)()
	repo, _, err := open(dir)
	if err != nil {
		return Version{}, err
	}
	c, err := repo.CommitObject(plumbing.NewHash(id))
	if err != nil {
		return Version{}, fmt.Errorf("versão não encontrada")
	}
	snapshot(dir, "Antes de restaurar o projeto")
	target, err := c.Tree()
	if err != nil {
		return Version{}, err
	}
	keep := map[string]bool{}
	err = target.Files().ForEach(func(f *object.File) error {
		keep[f.Name] = true
		content, err := f.Contents()
		if err != nil {
			return err
		}
		return writeFile(dir, f.Name, content)
	})
	if err != nil {
		return Version{}, err
	}
	// remove arquivos versionados que não existiam na versão escolhida
	if head, err := repo.Head(); err == nil {
		if hc, err := repo.CommitObject(head.Hash()); err == nil {
			if ht, err := hc.Tree(); err == nil {
				ht.Files().ForEach(func(f *object.File) error {
					if !keep[f.Name] {
						os.Remove(filepath.Join(dir, filepath.FromSlash(f.Name)))
					}
					return nil
				})
			}
		}
	}
	v, _, err := snapshot(dir, "Restaurado o projeto (versão de "+describe(c)+")")
	return v, err
}

func writeFile(dir, rel, content string) error {
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(content), 0o644)
}

// Export grava os arquivos da versão id em dst (S27: PDF com diferenças).
func Export(dir, id, dst string) error {
	defer lock(dir)()
	repo, _, err := open(dir)
	if err != nil {
		return err
	}
	c, err := repo.CommitObject(plumbing.NewHash(id))
	if err != nil {
		return fmt.Errorf("versão não encontrada")
	}
	tree, err := c.Tree()
	if err != nil {
		return err
	}
	return tree.Files().ForEach(func(f *object.File) error {
		content, err := f.Contents()
		if err != nil {
			return err
		}
		return writeFile(dst, f.Name, content)
	})
}

// Push envia o histórico ao repositório remoto url (S29: backup). token vazio
// = sem autenticação (ex.: pasta/arquivo local). Já atualizado não é erro.
func Push(dir, url, token string) error {
	defer lock(dir)()
	repo, _, err := open(dir)
	if err != nil {
		return err
	}
	const name = "overtex-backup"
	if r, err := repo.Remote(name); err == nil {
		if urls := r.Config().URLs; len(urls) != 1 || urls[0] != url {
			_ = repo.DeleteRemote(name)
		}
	}
	if _, err := repo.Remote(name); err != nil {
		if _, err := repo.CreateRemote(&gitconfig.RemoteConfig{Name: name, URLs: []string{url}}); err != nil {
			return err
		}
	}
	opts := &git.PushOptions{RemoteName: name, RefSpecs: []gitconfig.RefSpec{"refs/heads/*:refs/heads/*"}}
	if token != "" {
		opts.Auth = &githttp.BasicAuth{Username: "overtex", Password: token}
	}
	err = repo.Push(opts)
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		return nil
	}
	return err
}
