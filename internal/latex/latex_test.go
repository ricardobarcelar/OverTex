package latex

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func reader(files map[string]string) Reader {
	return func(rel string) (string, error) {
		s, ok := files[rel]
		if !ok {
			return "", errors.New("não existe")
		}
		return s, nil
	}
}

func TestS03_OutlineFollowsInputs(t *testing.T) {
	files := map[string]string{
		"main.tex":  "\\begin{document}\n\\input{cap/a}\n\\include{cap/b.tex}\n\\end{document}",
		"cap/a.tex": "\\chapter{Introdução}\n\\section{Objetivos}\n% \\section{Oculta}\n\\subsection*{Geral}",
		"cap/b.tex": "\\chapter[curto]{Metodologia \\textbf{forte}}",
	}
	got := Outline("main.tex", reader(files))
	want := []Section{
		{1, "chapter", "Introdução", "cap/a.tex", 1},
		{2, "section", "Objetivos", "cap/a.tex", 2},
		{3, "subsection", "Geral", "cap/a.tex", 4},
		{1, "chapter", "Metodologia forte", "cap/b.tex", 1},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestOutlineCycle(t *testing.T) {
	got := Outline("main.tex", reader(map[string]string{"main.tex": "\\input{main}\\section{A}"}))
	if len(got) != 1 {
		t.Fatal(got)
	}
}

func TestStripComment(t *testing.T) {
	if s := StripComment(`50\% feito % comentário`); s != `50\% feito ` {
		t.Error(s)
	}
}

const sampleLog = `This is pdfTeX
(./main.tex
./capitulos/introducao.tex:12: Undefined control sequence.
l.12 \comandoinexistente

! LaTeX Error: File ` + "`" + `inexistente.sty' not found.

l.5 \usepackage
LaTeX Warning: Citation ` + "`" + `xpto' on page 3 undefined on input line 7.
Package hyperref Warning: Token not allowed in a PDF string
(hyperref)                removing ` + "`" + `math shift' on input line 40.
`

func TestS04_CA5_ParseLog(t *testing.T) {
	is := ParseLog(sampleLog)
	if len(is) != 4 {
		t.Fatalf("got %d: %+v", len(is), is)
	}
	e := is[0]
	if e.Context != `\comandoinexistente` || e.Severity != "error" || e.File != "capitulos/introducao.tex" || e.Line != 12 || !strings.Contains(e.Hint, "Comando desconhecido") {
		t.Errorf("%+v", e)
	}
	if is[1].Line != 5 || !strings.Contains(is[1].Hint, "não encontrado") {
		t.Errorf("%+v", is[1])
	}
	if is[2].Severity != "warning" || is[2].Line != 7 {
		t.Errorf("%+v", is[2])
	}
	if is[3].Line != 40 || !strings.Contains(is[3].Message, "removing") {
		t.Errorf("%+v", is[3])
	}
}

func TestS04_CA4_Missing(t *testing.T) {
	c := NewCompiler()
	c.LookPath = func(string) (string, error) { return "", errors.New("nope") }
	r := c.Compile(context.Background(), t.TempDir(), "main.tex")
	if !r.Missing || r.OK || !strings.Contains(r.Message, "LaTeX não instalado") {
		t.Errorf("%+v", r)
	}
}

func TestS05_CA7_EnsurePackages(t *testing.T) {
	src := "\\documentclass{article}\n\\usepackage[utf8]{inputenc}\n\\usepackage{amsmath,booktabs}\n% \\usepackage{multirow}\n\\begin{document}\nx\n\\end{document}\n"
	out, added := EnsurePackages(src, []string{"booktabs", "multirow", "longtable"})
	if strings.Join(added, ",") != "multirow,longtable" {
		t.Fatal(added)
	}
	if !strings.Contains(out, "\\usepackage{multirow}\n\\usepackage{longtable}\n\\begin{document}") {
		t.Error(out)
	}
	if DocumentClass(out) != "article" {
		t.Error("classe")
	}
}

func TestDocumentClassMultiline(t *testing.T) {
	if c := DocumentClass("\\documentclass[\n 12pt,\n a4paper\n]{abntex2}"); c != "abntex2" {
		t.Error(c)
	}
}

func TestS04_CA6_Engine(t *testing.T) {
	cases := map[string]string{
		"\\documentclass{article}":                              "pdflatex",
		"% !TEX program = xelatex\n\\documentclass{article}":    "xelatex",
		"%!TeX TS-program = lualatex\n":                         "lualatex",
		"\\usepackage{fontspec}\n":                              "xelatex",
		"% \\usepackage{fontspec}\n":                            "pdflatex",
		"\\usepackage{amsmath,unicode-math}\n\\begin{document}": "xelatex",
	}
	for src, want := range cases {
		if got := Engine(src); got != want {
			t.Errorf("%q: %s (quer %s)", src, got, want)
		}
	}
	if BuildPDF("src/tese.tex") != "build/tese.pdf" {
		t.Error(BuildPDF("src/tese.tex"))
	}
}

func TestOutlineMainEmSubpasta(t *testing.T) {
	files := map[string]string{
		"src/main.tex":  "\\input{cap/a}",
		"src/cap/a.tex": "\\chapter{A}",
	}
	got := Outline("src/main.tex", reader(files))
	if len(got) != 1 || got[0].File != "src/cap/a.tex" {
		t.Fatal(got)
	}
}

// Log quebrado em 79 colunas: erro de pacote em várias linhas (babel).
func TestParseLogLinhasQuebradas(t *testing.T) {
	log := "/usr/share/texlive/texmf-dist/tex/generic/babel/babel.sty:4254: Package babel E\n" +
		"rror: Unknown option 'spanish'. Either you misspelled it\n" +
		"(babel)                or the language definition file spanish.ldf was not foun\n" +
		"d.\n" +
		"\n" +
		"See the babel package documentation for explanation.\n" +
		"\n" +
		"LaTeX Warning: Unused global option(s):\n" +
		"    [mestrado].\n"
	is := ParseLog(log)
	if len(is) != 2 {
		t.Fatalf("got %d: %+v", len(is), is)
	}
	want := "Package babel Error: Unknown option 'spanish'. Either you misspelled it or the language definition file spanish.ldf was not found."
	if is[0].Message != want || is[0].Line != 4254 {
		t.Errorf("erro: %q", is[0].Message)
	}
	if is[1].Message != "Unused global option(s): [mestrado]." {
		t.Errorf("aviso: %q", is[1].Message)
	}
}

// "on input line N" é do arquivo aberto no momento, não do principal.
func TestParseLogArquivoDoAviso(t *testing.T) {
	log := "(./thesis.tex (/usr/share/texlive/x/babel.sty (babel) ok)\n" +
		"(./tex/citacoes.tex [7]\n" +
		"LaTeX Warning: Reference `sec-x' on page 7 undefined on input line 119.\n" +
		")\n" +
		"LaTeX Warning: Citation `y' on page 8 undefined on input line 30.\n"
	is := ParseLog(log)
	if len(is) != 2 || is[0].File != "tex/citacoes.tex" || is[0].Line != 119 || is[1].File != "thesis.tex" {
		t.Fatalf("%+v", is)
	}
}

// O texto de um "Underfull \\hbox" pode ter "(" solto: não é arquivo.
func TestParseLogParentesesNaCaixa(t *testing.T) {
	log := "(./thesis.tex\n(./tex/citacoes.tex\n" +
		"Underfull \\hbox (badness 10000) in paragraph at lines 66--68\n" +
		"[]\\TU/lmr/m/n/10.95 Depois, ... que prefiro ([][]DEPOI-\n []\n\n" +
		"LaTeX Warning: Reference `sec-x' on page 8 undefined on input line 119.\n"
	for _, is := range ParseLog(log) {
		if strings.Contains(is.Message, "sec-x") {
			if is.File != "tex/citacoes.tex" || is.Line != 119 {
				t.Fatalf("%+v", is)
			}
			return
		}
	}
	t.Fatal("aviso sec-x não encontrado")
}

func TestS31_CA2_ProgramaFaltando(t *testing.T) {
	out := "Running 'biber  \"m.bcf\"'\nsh: 1: biber: not found\nsh: 1: biber: not found\n'xelatex' is not recognized as an internal or external command,\n"
	is := MissingPrograms(out)
	if len(is) != 2 || is[0].Message != "Program not found: biber" || is[1].Message != "Program not found: xelatex" {
		t.Fatalf("%+v", is)
	}
}

// Modelo cuja classe local carrega fontspec (ex.: capa em Arial) → XeLaTeX.
func TestEngineInClasseLocal(t *testing.T) {
	dir := t.TempDir()
	w := func(rel, s string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(s), 0o644)
	}
	w("thesis.tex", "\\documentclass[mestrado]{packages/ic}\n\\begin{document}x\\end{document}\n")
	w("packages/ic.cls", "\\LoadClass{abntex2}\n\\ifthenelse{\\boolean{xetex}}{\n  \\RequirePackage{fontspec}\n}{}\n")
	if e := EngineIn(dir, "thesis.tex"); e != "xelatex" {
		t.Errorf("classe local: %s", e)
	}
	// comentário mágico vence
	w("thesis.tex", "% !TEX program = pdflatex\n\\documentclass{packages/ic}\n")
	if e := EngineIn(dir, "thesis.tex"); e != "pdflatex" {
		t.Errorf("mágico: %s", e)
	}
	// preâmbulo em \input, pacote local, subpasta
	w("src/main.tex", "\\documentclass{article}\n\\input{preambulo}\n")
	w("src/preambulo.tex", "\\usepackage{meuestilo}\n")
	w("src/meuestilo.sty", "\\directlua{x=1}\n")
	if e := EngineIn(dir, "src/main.tex"); e != "lualatex" {
		t.Errorf("lua: %s", e)
	}
	// só pacotes do sistema; fontspec comentado
	w("a.tex", "\\documentclass{article}\n\\usepackage{amsmath}\n% \\usepackage{fontspec}\n\\input{a}\n")
	if e := EngineIn(dir, "a.tex"); e != "pdflatex" {
		t.Errorf("pdf: %s", e)
	}
}
