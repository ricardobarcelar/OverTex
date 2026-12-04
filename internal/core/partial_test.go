package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestS26_FontesParciais(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Parc", "abntex2")
	src, err := s.partialSource(p.ID, p.Main, "capitulos/metodologia.tex")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(src, "% \\input{capitulos/introducao}") || !strings.Contains(src, "\n\\input{capitulos/metodologia}\n") {
		t.Fatal(src)
	}
	orig, _ := s.ReadFile(p.ID, p.Main)
	if strings.Count(src, "\n") != strings.Count(orig, "\n") {
		t.Fatal("mudou o número de linhas")
	}
	if _, err := s.partialSource(p.ID, p.Main, "nao-incluido.tex"); err == nil {
		t.Fatal("aceitou arquivo não incluído")
	}
}

// S26 CA1/CA2: só o capítulo; depois, tudo de novo.
func TestS26_CA1_CA2_CompilarCapitulo(t *testing.T) {
	if _, err := exec.LookPath("latexmk"); err != nil {
		t.Skip("LaTeX não instalado")
	}
	s := newSvc(t)
	p := create(t, s, "Parc", "abntex2")
	r, err := s.CompilePartial(p.ID, "capitulos/metodologia.tex")
	if err != nil || r.PDF == "" || r.Partial != "capitulos/metodologia.tex" {
		t.Fatalf("%+v %v", r.Message, err)
	}
	dir, _ := s.projectDir(p.ID)
	log, _ := os.ReadFile(filepath.Join(dir, "build", "main.log"))
	if strings.Contains(string(log), "capitulos/introducao.tex") || !strings.Contains(string(log), "capitulos/metodologia.tex") {
		t.Fatal("log da parcial não bate")
	}
	if _, err := os.Stat(filepath.Join(dir, PartialFile)); err == nil {
		t.Fatal("arquivo temporário ficou")
	}
	r, _ = s.Compile(p.ID)
	log, _ = os.ReadFile(filepath.Join(dir, "build", "main.log"))
	if r.PDF == "" || !strings.Contains(string(log), "capitulos/introducao.tex") {
		t.Fatal("compilação completa não voltou")
	}
}
