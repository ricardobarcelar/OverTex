package core

import (
	"strings"
	"testing"
)

func TestS11_CA1_CA2_CA3_CA4_CA5_Packages(t *testing.T) {
	s := newSvc(t)
	create(t, s, "A", "artigo") // amsmath,amssymb em lista; booktabs; hyperref
	st, err := s.Packages("a")
	if err != nil {
		t.Fatal(err)
	}
	active := map[string]bool{}
	for _, p := range st {
		active[p.Name] = p.Active
	}
	if !active["amssymb"] || !active["booktabs"] || active["siunitx"] {
		t.Errorf("%v", active)
	}
	if w, err := s.SetPackage("a", "siunitx", true, ""); err != nil || len(w) != 0 {
		t.Fatal(w, err)
	}
	src, _ := s.ReadFile("a", "main.tex")
	if !strings.Contains(src, "\\usepackage{siunitx}\n\\begin{document}") {
		t.Error(src)
	}
	s.SetPackage("a", "amssymb", false, "")
	src, _ = s.ReadFile("a", "main.tex")
	if strings.Contains(src, "amssymb") || !strings.Contains(src, "amsmath") {
		t.Error(src)
	}
	s.SetPackage("a", "hyperref", true, "colorlinks")
	src, _ = s.ReadFile("a", "main.tex")
	if !strings.Contains(src, "\\usepackage[colorlinks]{hyperref}") {
		t.Error(src)
	}
	s.SetPackage("a", "natbib", true, "")
	w, _ := s.SetPackage("a", "biblatex", true, "style=abnt")
	if len(w) != 1 || !strings.Contains(w[0], "natbib") {
		t.Error(w)
	}
}
