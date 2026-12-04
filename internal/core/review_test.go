package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"overtex/internal/tools"
)

// S27 CA1/CA2: \todo gerado, listado e resolvido.
func TestS27_CA1_CA2_Comentarios(t *testing.T) {
	s := newSvc(t)
	p := create(t, s, "Rev", "artigo")
	sn := s.CommentSnippet("rever 50% disso")
	if sn.Latex != `\todo{rever 50\% disso}` || sn.Packages[0] != "todonotes" {
		t.Fatalf("%+v", sn)
	}
	s.WriteFile(p.ID, "cap.tex", "Texto \\todo{ver isto} aqui.\n\\todo[inline]{outro}\n% \\todo{comentado}\n")
	cs, err := s.Comments(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	var mine []Comment
	for _, c := range cs {
		if c.File == "cap.tex" {
			mine = append(mine, c)
		}
	}
	if len(mine) != 2 || mine[0].Text != "ver isto" || mine[1].Line != 2 {
		t.Fatalf("%+v", mine)
	}
	if err := s.ResolveComment(p.ID, "cap.tex", 1, "ver isto"); err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveComment(p.ID, "cap.tex", 2, "outro"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ReadFile(p.ID, "cap.tex"); got != "Texto aqui.\n% \\todo{comentado}\n" {
		t.Fatalf("%q", got)
	}
	if err := s.ResolveComment(p.ID, "cap.tex", 1, "nada"); err == nil {
		t.Fatal("resolveu comentário inexistente")
	}
}

func TestS27_SemLatexdiff(t *testing.T) {
	s := newSvc(t)
	s.Tools = tools.New(t.TempDir())
	s.Tools.LookSystem = func(string) (string, error) { return "", errors.New("não") }
	p := create(t, s, "Rev", "artigo")
	if _, err := s.DiffPDF(p.ID, "abc"); !errors.Is(err, ErrNoLatexdiff) {
		t.Fatal(err)
	}
}

// S27 CA3: PDF com diferenças (latexdiff falso que devolve o texto atual; LaTeX real).
func TestS27_CA3_DiffPDF(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script sh")
	}
	if _, err := exec.LookPath("latexmk"); err != nil {
		t.Skip("LaTeX não instalado")
	}
	s := newSvc(t)
	data := t.TempDir()
	os.MkdirAll(filepath.Join(data, "bin"), 0o755)
	argsFile := filepath.Join(data, "args")
	os.WriteFile(filepath.Join(data, "bin", "latexdiff"), []byte("#!/bin/sh\necho \"$@\" > "+argsFile+"\nfor a; do last=$a; done\ncat \"$last\"\n"), 0o755)
	s.Tools = tools.New(data)
	p := create(t, s, "Rev", "artigo")
	v, err := s.Snapshot(p.ID, "primeira")
	if err != nil || v == nil {
		vs, _ := s.History(p.ID)
		if len(vs) == 0 {
			t.Fatal("sem versão", err)
		}
		v = &vs[0]
	}
	src, _ := s.ReadFile(p.ID, p.Main)
	s.WriteFile(p.ID, p.Main, strings.Replace(src, `\end{document}`, "Texto novo.\n\\end{document}", 1))
	rel, err := s.DiffPDF(p.ID, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := s.Resolve(p.ID, rel)
	if st, err := os.Stat(abs); err != nil || st.Size() == 0 || !strings.HasSuffix(rel, "-diferencas.pdf") {
		t.Fatal(rel, err)
	}
	if b, _ := os.ReadFile(argsFile); !strings.Contains(string(b), "--flatten") {
		t.Fatalf("args %s", b)
	}
}
