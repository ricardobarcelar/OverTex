package core

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"overtex/internal/tools"
)

// fakeTinyTeX instala um TinyTeX de mentira: latexmk falha com pacote faltando
// até o tlmgr "instalar" lipsum.
func fakeTinyTeX(t *testing.T) *tools.Manager {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("scripts sh")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "TinyTeX", "bin", "x86_64-linux")
	os.MkdirAll(bin, 0o755)
	marker := filepath.Join(dir, "lipsum-ok")
	latexmk := `#!/bin/sh
for a in "$@"; do case "$a" in -outdir=*) out="${a#-outdir=}";; esac; done
mkdir -p "$out"
if [ -f ` + marker + ` ]; then echo "%PDF-1.5" > "$out/main.pdf"; echo ok > "$out/main.log"; exit 0; fi
printf "./main.tex:2: LaTeX Error: File \140lipsum.sty' not found.\n" > "$out/main.log"; exit 12
`
	tlmgr := `#!/bin/sh
if [ "$1" = search ]; then printf 'lipsum:\n\ttexmf-dist/tex/latex/lipsum/lipsum.sty\n'; exit 0; fi
if [ "$1" = install ] && [ "$2" = lipsum ]; then touch ` + marker + `; fi
`
	os.WriteFile(filepath.Join(bin, "latexmk"), []byte(latexmk), 0o755)
	os.WriteFile(filepath.Join(bin, "tlmgr"), []byte(tlmgr), 0o755)
	m := tools.New(dir)
	m.LookSystem = func(string) (string, error) { return "", errors.New("não") }
	return m
}

func TestS30_CA3_InstalaPacoteECompila(t *testing.T) {
	s := newSvc(t)
	s.Tools = fakeTinyTeX(t)
	p, err := s.CreateProject("Lip", []UploadFile{{Name: "main.tex", Data: []byte("\\documentclass{article}\n\\usepackage{lipsum}\n\\begin{document}\nx\n\\end{document}\n")}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Compile(p.ID)
	if err != nil || !r.OK || len(r.Installed) != 1 || r.Installed[0] != "lipsum" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestS30_CA1_SemLatex(t *testing.T) {
	s := newSvc(t)
	s.Tools = tools.New(t.TempDir())
	s.Tools.LookSystem = func(string) (string, error) { return "", errors.New("não") }
	p := create(t, s, "SemTeX", "artigo")
	r, _ := s.Compile(p.ID)
	if !r.Missing || s.ToolsStatus().TeX.State != tools.Missing {
		t.Fatalf("%+v", r)
	}
	if err := s.InstallTool("xyz"); err == nil {
		t.Error("ferramenta desconhecida")
	}
}
