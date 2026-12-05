package core

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"overtex/internal/tools"
)

// S21 CA2: sem pandoc → erro próprio (a interface oferece instalar).
func TestS21_CA2_SemPandoc(t *testing.T) {
	s := newSvc(t)
	s.Tools = tools.New(t.TempDir())
	s.Tools.LookSystem = func(string) (string, error) { return "", errors.New("não") }
	p := create(t, s, "Word", "abntex2")
	if _, err := s.ExportWord(p.ID); !errors.Is(err, ErrNoPandoc) {
		t.Fatalf("err = %v", err)
	}
}

// Argumentos: citeproc + bib + CSL ABNT, rodando na pasta do principal.
func TestS21_ArgumentosPandoc(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script sh")
	}
	s := newSvc(t)
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "bin"), 0o755)
	argsFile := filepath.Join(dir, "args")
	script := "#!/bin/sh\necho \"$@\" > " + argsFile + "\nwhile [ $# -gt 0 ]; do if [ \"$1\" = -o ]; then echo docx > \"$2\"; fi; shift; done\n"
	os.WriteFile(filepath.Join(dir, "bin", "pandoc"), []byte(script), 0o755)
	s.Tools = tools.New(dir)
	s.Tools.LookSystem = func(string) (string, error) { return "", errors.New("não") }
	p := create(t, s, "Word", "abntex2")
	rel, err := s.ExportWord(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	abs, name, err := ProjectFilePath(s, p.ID, rel)
	if err != nil || name != "Word.docx" {
		t.Fatalf("%s %s %v", abs, name, err)
	}
	b, _ := os.ReadFile(argsFile)
	for _, want := range []string{"--citeproc", "--bibliography", "abnt.csl", "-t docx", "lang=pt-BR"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("faltou %q em %s", want, b)
		}
	}
}

// S21 CA1: com pandoc de verdade, gera .docx válido com o título do capítulo.
func TestS21_CA1_DocxReal(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("pandoc não instalado")
	}
	s := newSvc(t)
	p := create(t, s, "Word", "artigo")
	src, _ := s.ReadFile(p.ID, p.Main)
	s.WriteFile(p.ID, p.Main, strings.Replace(src, `\end{document}`, "\\section{Capítulo Exportado}\nTexto.\n\\end{document}", 1))
	rel, err := s.ExportWord(p.ID)
	if err != nil && strings.Contains(err.Error(), "é antigo") {
		t.Skip("pandoc do sistema antigo (< 2.11): " + err.Error())
	}
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := s.Resolve(p.ID, rel)
	zr, err := zip.OpenReader(abs)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			if !strings.Contains(string(b), "Capítulo Exportado") {
				t.Fatal("título não encontrado no docx")
			}
			return
		}
	}
	t.Fatal("sem word/document.xml")
}

// pandoc < 2.11 (Ubuntu 22.04): usa o filtro pandoc-citeproc; sem ele, pede o
// pandoc atual com mensagem que a interface entende ("falta o pandoc").
func TestS21_PandocAntigo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script sh")
	}
	s := newSvc(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	argsFile := filepath.Join(dir, "args")
	script := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo pandoc 2.9.2.1; exit 0; fi\necho \"$@\" > " + argsFile +
		"\nwhile [ $# -gt 0 ]; do if [ \"$1\" = -o ]; then echo docx > \"$2\"; fi; shift; done\n"
	os.WriteFile(filepath.Join(bin, "pandoc"), []byte(script), 0o755)
	s.Tools = tools.New(dir)
	s.Tools.LookSystem = func(string) (string, error) { return "", errors.New("não") }
	p := create(t, s, "Word", "abntex2")
	if _, err := s.ExportWord(p.ID); err == nil || !strings.Contains(err.Error(), "falta o pandoc") {
		t.Fatalf("err = %v", err)
	}
	os.WriteFile(filepath.Join(bin, "pandoc-citeproc"), []byte("#!/bin/sh\n"), 0o755)
	if _, err := s.ExportWord(p.ID); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(argsFile)
	if !strings.Contains(string(b), "--filter pandoc-citeproc") || strings.Contains(string(b), "--citeproc ") {
		t.Errorf("args: %s", b)
	}
}
