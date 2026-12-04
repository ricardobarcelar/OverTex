package latex

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func needLatex(t *testing.T, bins ...string) {
	t.Helper()
	for _, b := range append([]string{"latexmk"}, bins...) {
		if _, err := exec.LookPath(b); err != nil {
			t.Skip(b + " não instalado")
		}
	}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, c := range files {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestS04_CA7_PrincipalEmSubpasta(t *testing.T) {
	needLatex(t, "pdflatex")
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"src/main.tex":  "\\documentclass{article}\n\\begin{document}\n\\input{cap/a}\n\\end{document}\n",
		"src/cap/a.tex": "Texto.\n\\comandoinexistente\n",
	})
	r := NewCompiler().Compile(context.Background(), dir, "src/main.tex")
	if r.PDF != "build/main.pdf" {
		t.Fatalf("pdf=%q msg=%s", r.PDF, r.Message)
	}
	var found bool
	for _, is := range r.Issues {
		if is.File == "src/cap/a.tex" && is.Line == 2 && strings.Contains(is.Hint, "Comando desconhecido") {
			found = true
		}
	}
	if !found {
		t.Errorf("erro não apontou src/cap/a.tex:2: %+v", r.Issues)
	}
}

func TestS04_CA6_CompilaComXelatex(t *testing.T) {
	needLatex(t, "xelatex")
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"main.tex": "\\documentclass{article}\n\\usepackage{fontspec}\n\\begin{document}\nOlá\n\\end{document}\n",
	})
	r := NewCompiler().Compile(context.Background(), dir, "main.tex")
	if !r.OK || r.Engine != "xelatex" || r.PDF == "" {
		t.Fatalf("%+v", r.Message+" "+r.Engine)
	}
}
