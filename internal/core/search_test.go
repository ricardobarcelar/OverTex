package core

import (
	"strings"
	"testing"
)

func TestS24_BuscarSubstituir(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Busca", "artigo")
	s.WriteFile(p.ID, "a.tex", "O método foi bom.\nMétodos variados; metodologia.\n")
	s.WriteFile(p.ID, "b.tex", "Outro método aqui.\n")
	// CA1: dois arquivos, com linha
	hits, err := s.Search(p.ID, "método", SearchOpts{})
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{}
	for _, h := range hits {
		files[h.File] = true
	}
	if !files["a.tex"] || !files["b.tex"] {
		t.Fatalf("%+v", hits)
	}
	// CA3: palavra inteira não casa "Métodos"
	hits, _ = s.Search(p.ID, "método", SearchOpts{WholeWord: true})
	for _, h := range hits {
		if h.File == "a.tex" && h.Line == 2 {
			t.Fatalf("palavra inteira casou dentro de outra: %+v", h)
		}
	}
	// col em caracteres
	if h := hits[0]; h.File == "a.tex" && (h.Col != 2 || h.Len != 6) {
		t.Fatalf("col/len %+v", h)
	}
	// um só
	if n, err := s.Replace(p.ID, "método", "processo", SearchOpts{WholeWord: true}, "b.tex", 1, 6); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if b, _ := s.ReadFile(p.ID, "b.tex"); b != "Outro processo aqui.\n" {
		t.Fatalf("%q", b)
	}
	// CA2: todos, com regex e grupo
	n, err := s.ReplaceAll(p.ID, `(M|m)étodo\b`, "${1}odo", SearchOpts{Regex: true, CaseSensitive: true})
	if err != nil || n < 1 {
		t.Fatal(n, err)
	}
	if a, _ := s.ReadFile(p.ID, "a.tex"); !strings.HasPrefix(a, "O modo foi bom.") {
		t.Fatalf("%q", a)
	}
	if _, err := s.Search(p.ID, "(", SearchOpts{Regex: true}); err == nil {
		t.Fatal("regex inválida aceita")
	}
}
