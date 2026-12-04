package texpert

import (
	"strings"
	"testing"

	"overtex/internal/latex"
)

const sbcHead = "\\documentclass[12pt]{article}\n\n\\usepackage{sbc-template}\n\\usepackage{graphicx,url}\n\\usepackage[utf8]{inputenc}\n\\usepackage[brazil]{babel}\n\\usepackage[latin1]{inputenc}  \n\n\\begin{document}\nOlá\n\\end{document}"

func TestS14_CA3_InputencRepetido(t *testing.T) {
	lines := strings.Split(sbcHead, "\n")
	is := latex.Issue{Severity: "error", Line: 8, Message: "LaTeX Error: Option clash for package inputenc."}
	a := AdviseIn(is, "main.tex", lines, nil)
	if a.Fix == nil || a.Fix.Line != 7 || a.Fix.Old != lines[6] || !strings.HasPrefix(a.Fix.New, `% \usepackage[latin1]{inputenc}`) {
		t.Fatalf("%+v %+v", a, a.Fix)
	}
	if !strings.Contains(a.Explanation, "utf8 na linha 5") || !strings.Contains(a.Explanation, "latin1 na linha 7") {
		t.Error(a.Explanation)
	}
}

func TestS14_OptionClashGenerico(t *testing.T) {
	src := "\\documentclass{article}\n\\usepackage[margin=2cm]{geometry}\n\\usepackage{xcolor}\n\\usepackage[top=3cm]{geometry}\n\\begin{document}\n\\end{document}"
	lines := strings.Split(src, "\n")
	a := AdviseIn(latex.Issue{Severity: "error", Line: 5, Message: "LaTeX Error: Option clash for package geometry."}, "main.tex", lines, nil)
	if a.Fix == nil || a.Fix.Line != 2 {
		t.Fatalf("%+v", a)
	}
	want := "\\usepackage[margin=2cm,top=3cm]{geometry}\n\\usepackage{xcolor}\n% \\usepackage[top=3cm]{geometry}  % OverTex: opções movidas para a 1ª carga"
	if a.Fix.New != want || a.Fix.Old != strings.Join(lines[1:4], "\n") {
		t.Errorf("%q", a.Fix.New)
	}
	// carregado só uma vez (conflito com a classe): só explicação
	a = AdviseIn(latex.Issue{Severity: "error", Line: 3, Message: "LaTeX Error: Option clash for package xcolor."}, "main.tex", lines, nil)
	if a.Fix != nil || !strings.Contains(a.Explanation, `\PassOptionsToPackage`) {
		t.Errorf("%+v", a)
	}
}

func TestS14_CA4_MissingBeginDocument(t *testing.T) {
	lines := strings.Split(sbcHead, "\n")
	prev := latex.Issue{Severity: "error", File: "main.tex", Line: 8, Message: "LaTeX Error: Option clash for package inputenc."}
	is := latex.Issue{Severity: "error", File: "main.tex", Line: 8, Message: `LaTeX Error: Missing \begin{document}.`}
	if a := AdviseIn(is, "main.tex", lines, &prev); a.Title != "Consequência do erro anterior" {
		t.Errorf("%+v", a)
	}
	if a := AdviseIn(is, "main.tex", lines, nil); !strings.Contains(a.Explanation, "preâmbulo") {
		t.Errorf("%+v", a)
	}
	if a := AdviseIn(is, "cap.tex", []string{"Texto"}, nil); !strings.Contains(a.Explanation, "arquivo principal") {
		t.Errorf("%+v", a)
	}
}

func TestS16_CA4_DicaVisual(t *testing.T) {
	cases := map[string]string{
		"\\begin{itemize}\n\\item ": "Tab cria subitem",
		"Texto $":                   "clique duas vezes",
		"\\cite{":                   "passe o mouse",
		"\\begin{table}\n":          "assistente",
		"\\begin{resumo}\n":         "NBR 6028",
	}
	for prefix, want := range cases {
		if got := TipFor(prefix, true); !strings.Contains(got, want) {
			t.Errorf("%q → %q", prefix, got)
		}
	}
	if got := Tip("\\begin{itemize}\n\\item "); !strings.Contains(got, `\item`) {
		t.Error(got)
	}
}
