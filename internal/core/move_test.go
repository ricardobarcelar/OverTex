package core

import (
	"strings"
	"testing"
)

func lineOf(t *testing.T, s *Service, p, file, title string) int {
	t.Helper()
	out, _ := s.Outline(p)
	for _, o := range out {
		if o.File == file && o.Title == title {
			return o.Line
		}
	}
	t.Fatalf("seção %q não achada", title)
	return 0
}

// S25 CA1: mover seção dentro do arquivo.
func TestS25_CA1_MoverSecao(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Mover", "abntex2")
	f := "capitulos/introducao.tex"
	src, dst := lineOf(t, s, p.ID, f, "Organização do trabalho"), lineOf(t, s, p.ID, f, "Objetivos")
	if _, err := s.MoveSection(p.ID, f, src, f, dst); err != nil {
		t.Fatal(err)
	}
	got, _ := s.ReadFile(p.ID, f)
	org, obj := strings.Index(got, `\section{Organização do trabalho}`), strings.Index(got, `\section{Objetivos}`)
	if org < 0 || obj < 0 || org > obj || !strings.Contains(got, "Descreva como o texto está organizado.\n\n\\section{Objetivos}") {
		t.Fatalf("%s", got)
	}
	if !strings.HasSuffix(got, "\\end{itemize}\n") {
		t.Fatalf("fim: %q", got[len(got)-30:])
	}
	// nível diferente
	if _, err := s.MoveSection(p.ID, f, lineOf(t, s, p.ID, f, "Objetivo geral"), f, lineOf(t, s, p.ID, f, "Objetivos")); err == nil {
		t.Fatal("aceitou nível diferente")
	}
}

// S25 CA2: capítulos em arquivos próprios trocam a ordem dos \input.
func TestS25_CA2_MoverCapitulo(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Mover", "abntex2")
	changed, err := s.MoveSection(p.ID, "capitulos/conclusao.tex", 1, "capitulos/referencial.tex", 1)
	if err != nil || changed != p.Main {
		t.Fatal(changed, err)
	}
	got, _ := s.ReadFile(p.ID, p.Main)
	if !strings.Contains(got, "\\input{capitulos/introducao}\n\\input{capitulos/conclusao}\n\\input{capitulos/referencial}\n\\input{capitulos/metodologia}\n") {
		t.Fatal(got)
	}
}
