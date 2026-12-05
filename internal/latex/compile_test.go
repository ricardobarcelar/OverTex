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

// pdfText extrai o texto do PDF (pula se não houver pdftotext).
func pdfText(t *testing.T, pdf string) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext não instalado")
	}
	b, err := exec.Command("pdftotext", pdf, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestS32_CA1_Glossario(t *testing.T) {
	needLatex(t, "pdflatex", "makeglossaries")
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"main.tex": "\\documentclass{article}\n\\usepackage{glossaries}\n\\makeglossaries\n" +
			"\\newglossaryentry{wysiwyg}{name=WYSIWYG,description={what you see is what you get}}\n" +
			"\\begin{document}\nTexto \\gls{wysiwyg}.\n\\printglossaries\n\\end{document}\n",
	})
	r := NewCompiler().Compile(context.Background(), dir, "main.tex")
	if !r.OK {
		t.Fatalf("%s\n%s", r.Message, r.Log)
	}
	if txt := pdfText(t, filepath.Join(dir, r.PDF)); !strings.Contains(txt, "what you see is what you get") {
		t.Errorf("glossário não saiu no PDF:\n%s", txt)
	}
}

func TestS32_CA2_ListaDeSiglas(t *testing.T) {
	needLatex(t, "pdflatex", "makeindex")
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"main.tex": "\\documentclass{article}\n\\usepackage[utf8]{inputenc}\n\\usepackage{nomencl}\n\\makenomenclature\n" +
			"\\begin{document}\nA ABNT\\nomenclature{ABNT}{Associacao Brasileira de Normas Tecnicas}.\n\\printnomenclature\n\\end{document}\n",
	})
	r := NewCompiler().Compile(context.Background(), dir, "main.tex")
	if !r.OK {
		t.Fatalf("%s\n%s", r.Message, r.Log)
	}
	if txt := pdfText(t, filepath.Join(dir, r.PDF)); !strings.Contains(txt, "Associacao Brasileira de Normas Tecnicas") {
		t.Errorf("lista de siglas não saiu no PDF:\n%s", txt)
	}
}

func TestS32_CA3_GeradorFaltando(t *testing.T) {
	out := "Latexmk: applying rule 'cusdep glo gls main'...\nCan't exec \"makeglossaries\": No such file or directory at /usr/bin/latexmk line 1.\n"
	is := MissingPrograms(out)
	if len(is) != 1 || !strings.Contains(is[0].Message, "makeglossaries") {
		t.Fatalf("%+v", is)
	}
}
