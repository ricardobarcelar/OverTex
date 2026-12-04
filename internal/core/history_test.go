package core

import (
	"strings"
	"testing"
)

func TestS10_Core(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Hist", "artigo")
	vs, err := s.History(p.ID)
	if err != nil || len(vs) != 1 || vs[0].Message != "Projeto criado" { // CA1
		t.Fatal(vs, err)
	}
	if strings.Contains(paths(t, s, p.ID), ".git") {
		t.Error(".git não deve aparecer na árvore")
	}
	if err := s.WriteFile(p.ID, ".git/config", "x"); err == nil {
		t.Error("escrever em .git deve falhar")
	}
	if v, err := s.Snapshot(p.ID, "x"); err != nil || v != nil { // CA2
		t.Fatal("sem mudança não cria versão", v, err)
	}
	src, _ := s.ReadFile(p.ID, p.Main)
	s.WriteFile(p.ID, p.Main, src+"% novo\n")
	v, err := s.Snapshot(p.ID, "Enviado ao orientador")
	if err != nil || v == nil {
		t.Fatal(err)
	}
	d, _ := s.VersionDiff(p.ID, v.ID)
	if len(d) != 1 || d[0].Added != 1 { // CA3
		t.Fatalf("%+v", d)
	}
	if _, err := s.RestoreFile(p.ID, vs[0].ID, "../x"); err == nil {
		t.Error("caminho inválido")
	}
	if _, err := s.RestoreFile(p.ID, vs[0].ID, p.Main); err != nil { // CA4
		t.Fatal(err)
	}
	if got, _ := s.ReadFile(p.ID, p.Main); got != src {
		t.Error("não restaurou")
	}
}
