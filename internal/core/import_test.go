package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string][]byte) {
	t.Helper()
	for rel, data := range files {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const sbcLike = "\\documentclass[12pt]{article}\n\\usepackage{graphicx,url}\n\\usepackage[utf8]{inputenc}\n\\usepackage[latin1]{inputenc}\n\n\\begin{document}\nOlá\n\\end{document}\n"

func TestS14_CA1_PastaDoDisco(t *testing.T) {
	s := newSvc(t)
	dir := filepath.Join(t.TempDir(), "template-latex")
	writeTree(t, dir, map[string][]byte{
		"sbc-template.tex": []byte(sbcLike), "sbc-template.sty": []byte("%"), "sbc.bst": []byte("%"),
		"sbc-template.bib": []byte("@misc{a,title={A}}"), "fig1.jpg": {0xff, 0xd8},
		"sbc-template.aux": []byte("x"), "sbc-template.log": []byte("x"), "sbc-template.dvi": []byte("x"),
		".git/config": []byte("x"),
	})
	p, err := s.CreateProjectFromPaths("", []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "template-latex" || p.Main != "sbc-template.tex" {
		t.Errorf("%+v", p)
	}
	got := paths(t, s, p.ID)
	for _, want := range []string{"sbc-template.tex", "sbc-template.sty", "sbc.bst", "sbc-template.bib", "fig1.jpg"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %s em %s", want, got)
		}
	}
	for _, bad := range []string{".aux", ".log", ".dvi", "config"} {
		if strings.Contains(got, bad) {
			t.Errorf("não devia importar %s: %s", bad, got)
		}
	}
}

func TestS14_CA2_Latin1(t *testing.T) {
	s := newSvc(t)
	latin := []byte("\\documentclass{article}\n\\usepackage[latin1]{inputenc}\n\\begin{document}\nInform\xe1tica \x93aspas\x94\n\\end{document}\n")
	p, err := s.CreateProject("L1", []UploadFile{{Name: "artigo.tex", Data: latin}})
	if err != nil {
		t.Fatal(err)
	}
	src, _ := s.ReadFile(p.ID, p.Main)
	if !strings.Contains(src, "Informática “aspas”") || !strings.Contains(src, `\usepackage[utf8]{inputenc}`) {
		t.Error(src)
	}
}

func TestS14_CA3_CompilaECorrigeInputenc(t *testing.T) {
	if _, err := exec.LookPath("latexmk"); err != nil {
		t.Skip("sem LaTeX")
	}
	s := newSvc(t)
	p, err := s.CreateProject("SBC", []UploadFile{{Name: "sbc.tex", Data: []byte(sbcLike)}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Compile(p.ID)
	if err != nil || len(r.Issues) == 0 {
		t.Fatalf("%+v %v", r.Issues, err)
	}
	as, err := s.Advise(p.ID, r.Issues)
	if err != nil || as[0].Fix == nil {
		t.Fatalf("%+v %v", as, err)
	}
	if err := s.ApplyFix(p.ID, *as[0].Fix); err != nil {
		t.Fatal(err)
	}
	r, _ = s.Compile(p.ID)
	for _, is := range r.Issues {
		if strings.Contains(is.Message, "Option clash") {
			t.Error("erro continua", is)
		}
	}
	if !r.OK {
		t.Errorf("%+v", r.Issues)
	}
}
