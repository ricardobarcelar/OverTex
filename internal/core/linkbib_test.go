package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// S22 CA1/CA2: vincular copia; compilar sincroniza; desvincular para.
func TestS22_BibVinculada(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Zot", "abntex2")
	ext := filepath.Join(t.TempDir(), "zotero.bib")
	os.WriteFile(ext, []byte("@book{zot1, title={Um}, author={A}, year={2020}}\n"), 0o644)
	lb, err := s.LinkBib(p.ID, ext)
	if err != nil || lb.Target == "" || lb.Synced.IsZero() {
		t.Fatalf("%+v %v", lb, err)
	}
	got, _ := s.ReadFile(p.ID, lb.Target)
	if !strings.Contains(got, "zot1") {
		t.Fatalf("não copiou: %q", got)
	}
	os.WriteFile(ext, []byte("@book{zot2, title={Dois}, author={B}, year={2021}}\n"), 0o644)
	s.Compile(p.ID)
	if got, _ := s.ReadFile(p.ID, lb.Target); !strings.Contains(got, "zot2") {
		t.Fatalf("compilar não sincronizou: %q", got)
	}
	if info, _ := s.GetProject(p.ID); info.LinkedBib == nil || info.LinkedBib.Source != ext {
		t.Fatalf("meta: %+v", info.LinkedBib)
	}
	if err := s.UnlinkBib(p.ID); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(ext, []byte("@book{zot3, title={Três}, author={C}, year={2022}}\n"), 0o644)
	s.Compile(p.ID)
	if got, _ := s.ReadFile(p.ID, lb.Target); strings.Contains(got, "zot3") {
		t.Fatal("desvinculado e ainda sincroniza")
	}
	if _, err := s.LinkBib(p.ID, "relativo.bib"); err == nil {
		t.Fatal("aceitou caminho relativo")
	}
}
