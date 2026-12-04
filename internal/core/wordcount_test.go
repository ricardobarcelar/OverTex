package core

import "testing"

func TestS20_WordCount(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Contar", "artigo")
	if err := s.WriteFile(p.ID, p.Main, "\\documentclass{article}\n\\begin{document}\nOi.\n\\input{cap}\n\\end{document}\n"); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteFile(p.ID, "cap.tex", "\\section{Um}\nDuas palavras.\n"); err != nil {
		t.Fatal(err)
	}
	wc, err := s.WordCount(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if wc.Total != 4 || len(wc.Parts) != 2 || wc.Parts[1].File != "cap.tex" || wc.Parts[1].Line != 1 {
		t.Fatalf("%+v", wc)
	}
}
