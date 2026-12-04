package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	git "github.com/go-git/go-git/v5"
)

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("tempo esgotado")
}

// S29 CA1: pasta configurada → salvar versão gera zip lá.
func TestS29_CA1_BackupPasta(t *testing.T) {
	t.Setenv("OVERTEX_CONFIG", t.TempDir())
	s := newSvc(t)
	p := create(t, s, "Minha Tese", "artigo")
	folder := t.TempDir()
	if _, err := s.SetBackup(p.ID, folder, "", ""); err != nil {
		t.Fatal(err)
	}
	src, _ := s.ReadFile(p.ID, p.Main)
	s.WriteFile(p.ID, p.Main, src+"\n% mudança\n")
	if v, err := s.Snapshot(p.ID, "Versão para o backup"); err != nil || v == nil {
		t.Fatal(v, err)
	}
	waitFor(t, func() bool {
		m, _ := filepath.Glob(filepath.Join(folder, "minha-tese-*.zip"))
		return len(m) == 1
	})
	waitFor(t, func() bool { b, _ := s.Backup(p.ID); return !b.Last.IsZero() })
	if _, err := s.SetBackup(p.ID, "relativa", "", ""); err == nil {
		t.Fatal("aceitou pasta relativa")
	}
}

// S29 CA2: remoto (repositório bare local) recebe os commits; token fora do projeto.
func TestS29_CA2_BackupRemoto(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("OVERTEX_CONFIG", cfg)
	s := newSvc(t)
	p := create(t, s, "Tese", "artigo")
	bare := filepath.Join(t.TempDir(), "tese.git")
	if _, err := git.PlainInit(bare, true); err != nil {
		t.Fatal(err)
	}
	b, err := s.SetBackup(p.ID, "", bare, "segredo")
	if err != nil || !b.HasToken {
		t.Fatal(b, err)
	}
	if st, _ := os.Stat(filepath.Join(cfg, "backup.json")); st == nil || st.Mode().Perm() != 0o600 {
		t.Fatal("token sem 0600")
	}
	dir, _ := s.projectDir(p.ID)
	if raw, _ := os.ReadFile(filepath.Join(dir, metaFile)); strings.Contains(string(raw), "segredo") {
		t.Fatal("token no projeto")
	}
	b, err = s.BackupNow(p.ID)
	if err != nil || b.Error != "" || b.Last.IsZero() {
		t.Fatal(b, err)
	}
	local, _ := git.PlainOpen(dir)
	head, _ := local.Head()
	remote, _ := git.PlainOpen(bare)
	if _, err := remote.CommitObject(head.Hash()); err != nil {
		t.Fatalf("commit não chegou ao remoto: %v", err)
	}
	// desligar
	if b, _ := s.SetBackup(p.ID, "", "", ""); b.Folder != "" || b.Remote != "" {
		t.Fatal(b)
	}
}
