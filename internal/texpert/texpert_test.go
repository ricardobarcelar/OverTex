package texpert

import (
	"strings"
	"testing"

	"overtex/internal/latex"
)

func adv(msg, ctx, line string) Advice {
	return Advise(latex.Issue{Severity: "error", Message: msg, Context: ctx, Line: 3}, "main.tex", line)
}

func TestS12_CA1_MissingDollar(t *testing.T) {
	a := adv("Missing $ inserted.", "", "A velocidade v_0 vale 3 % nota")
	if a.Fix == nil || a.Fix.New != "A velocidade $v_0$ vale 3 % nota" || !strings.Contains(a.Explanation, "fórmula") {
		t.Fatalf("%+v %+v", a, a.Fix)
	}
	if a.Fix.Old != "A velocidade v_0 vale 3 % nota" || a.Fix.Line != 3 || a.Fix.File != "main.tex" {
		t.Error(a.Fix)
	}
	if a := adv("Missing $ inserted.", "", "Arquivo nome_do_arquivo.txt e $x_1$"); a.Fix == nil || a.Fix.New != `Arquivo nome\_do\_arquivo.txt e $x_1$` {
		t.Errorf("%+v", a.Fix)
	}
	if a := adv("Missing $ inserted.", "", `Seja \alpha o ângulo`); a.Fix == nil || a.Fix.New != `Seja $\alpha$ o ângulo` {
		t.Errorf("%+v", a.Fix)
	}
}

func TestS12_CA2_PacoteFaltando(t *testing.T) {
	a := adv("Undefined control sequence.", `\toprule`, `\toprule`)
	if a.Fix == nil || len(a.Fix.Packages) != 1 || a.Fix.Packages[0] != "booktabs" {
		t.Fatalf("%+v", a)
	}
	a = Advise(latex.Issue{Message: "LaTeX Error: Environment align undefined."}, "main.tex", "")
	if a.Fix == nil || a.Fix.Packages[0] != "amsmath" {
		t.Fatalf("%+v", a)
	}
}

func TestS12_CA3_Digitacao(t *testing.T) {
	a := adv("Undefined control sequence.", `Texto \textbff`, `Texto \textbff{forte} e \textbf{x}`)
	if a.Fix == nil || a.Fix.New != `Texto \textbf{forte} e \textbf{x}` || a.Fix.Label != `Trocar por \textbf` {
		t.Fatalf("%+v %+v", a, a.Fix)
	}
	if closest("foo") != "" || closest("textbf") != "" {
		t.Error("sem sugestão")
	}
}

func TestS12_OutrosErros(t *testing.T) {
	if a := adv("Missing } inserted.", "", `\textbf{abc`); a.Fix == nil || a.Fix.New != `\textbf{abc}` {
		t.Errorf("%+v", a.Fix)
	}
	if a := adv("Misplaced alignment tab character &.", "", `P&D e \& ok`); a.Fix == nil || a.Fix.New != `P\&D e \& ok` {
		t.Errorf("%+v", a.Fix)
	}
	if a := adv("Unicode character – (U+2013)", "", "1990–2000"); a.Fix == nil || a.Fix.New != "1990--2000" {
		t.Errorf("%+v", a.Fix)
	}
	if a := adv("LaTeX Error: File `xyz.sty' not found.", "", ""); !strings.Contains(a.Explanation, "pasta do projeto") {
		t.Error(a)
	}
	if a := adv("Citation `silva' on page 1 undefined on input line 3.", "", ""); !strings.Contains(a.Title, "silva") {
		t.Error(a)
	}
}

func fixes(as []Advice) map[string]Advice {
	m := map[string]Advice{}
	for _, a := range as {
		m[a.Title] = a
	}
	return m
}

func TestS12_CA4_Revisao(t *testing.T) {
	src := strings.Join([]string{
		`\documentclass{article}`,
		`\begin{document}`,
		`Cresceu 50% no ano.`,
		`Ele disse "olá" e saiu... depois.`,
		`Um {\bf forte} aqui; veja a Figura \ref{fig:a}.`,
		`$$x^2$$`,
		`Fim do parágrafo.\\`,
		``,
		`\begin{figure}`,
		`\label{fig:a}`,
		`\caption{Teste}`,
		`\end{figure}`,
		`\begin{tabular}{ll}`,
		`a & b \\`,
		``,
		`\end{tabular}`,
		`\begin{verbatim}`,
		`"cru"...`,
		`\end{verbatim}`,
		`\[ a...b \]`,
		`\end{document}`,
	}, "\n")
	got := fixes(Review("main.tex", src))
	want := map[string]string{
		"% vira comentário":          `Cresceu 50\% no ano.`,
		"Aspas retas":                "Ele disse ``olá'' e saiu... depois.",
		"Reticências":                `Ele disse "olá" e saiu\ldots{} depois.`,
		"Comando de fonte antigo":    `Um \textbf{forte} aqui; veja a Figura \ref{fig:a}.`,
		"Espaço antes de \\ref":      `Um {\bf forte} aqui; veja a Figura~\ref{fig:a}.`,
		"Fórmula com $$":             `\[x^2\]`,
		`\\ para mudar de parágrafo`: `Fim do parágrafo.`,
		`\label antes de \caption`:   "\\caption{Teste}\n\\label{fig:a}",
	}
	for title, nl := range want {
		a, ok := got[title]
		if !ok || a.Fix == nil {
			t.Errorf("faltou %q", title)
			continue
		}
		if a.Fix.New != nl {
			t.Errorf("%s: %q", title, a.Fix.New)
		}
	}
	if len(got) != len(want) {
		t.Errorf("sugestões extras: %d (verbatim/tabela/matemática não revisam)", len(got))
		for k, a := range got {
			t.Log(k, a.Line)
		}
	}
}

func TestS12_CA5_Dica(t *testing.T) {
	cases := map[string]string{
		"\\begin{table}\n\\begin{tabular}{ll}\na & ":   "booktabs",
		"\\begin{figure}\n\\centering\n":               "Figura",
		"texto $x":                                     "Símbolos",
		"como diz \\cite{sil":                          "Citar",
		"\\begin{itemize}\n\\item a\n\\end{itemize}\n": "",
	}
	for prefix, want := range cases {
		got := Tip(prefix)
		if want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%q → %q", prefix, got)
		}
	}
}

func TestIdiomaBabelFaltando(t *testing.T) {
	a := Advise(latex.Issue{Severity: "error", Message: "Package babel Error: Unknown option 'spanish'. Either you misspelled it or the language definition file spanish.ldf was not found."}, "main.tex", "")
	if a.Title != "Falta instalar: idioma espanhol" || a.Fix == nil || a.Fix.Install == nil || a.Fix.Install.Debian != "texlive-lang-spanish" || a.Fix.Label != "Instalar idioma espanhol" {
		t.Fatalf("%+v %+v", a, a.Fix)
	}
	a = Advise(latex.Issue{Severity: "error", Message: "LaTeX Error: File `lipsum.sty' not found."}, "main.tex", "")
	if a.Fix == nil || a.Fix.Install == nil || a.Fix.Install.TL != "lipsum" {
		t.Fatalf("%+v", a)
	}
	a = Advise(latex.Issue{Severity: "error", Message: "Program not found: biber"}, "main.tex", "")
	if a.Fix == nil || a.Fix.Install.Debian != "biber" || !strings.Contains(a.Explanation, "referências") {
		t.Fatalf("%+v", a)
	}
	if a := Advise(latex.Issue{Message: "LaTeX Error: File `meumodelo.sty' not found."}, "main.tex", ""); a.Fix != nil || !strings.Contains(a.Explanation, "pasta do projeto") {
		t.Fatalf("%+v", a)
	}
}

func TestOpcaoSemEfeito(t *testing.T) {
	lines := []string{"% modelo", `\documentclass[mestrado, pos-defesa]{packages/ic}`, `\begin{document}`}
	a := AdviseIn(latex.Issue{Severity: "warning", Message: "Unused global option(s): [mestrado]."}, "thesis.tex", lines, nil)
	if a.Line != 2 || a.Fix == nil || a.Fix.New != `\documentclass[pos-defesa]{packages/ic}` || !strings.Contains(a.Title, "mestrado") {
		t.Fatalf("%+v %+v", a, a.Fix)
	}
	a = AdviseIn(latex.Issue{Message: "Unused global option(s): [a,b]."}, "m.tex", []string{`\documentclass[a,b]{article}`}, nil)
	if a.Fix == nil || a.Fix.New != `\documentclass{article}` {
		t.Fatalf("%+v", a.Fix)
	}
}

func TestAvisoPdftexNaoDetectado(t *testing.T) {
	a := Advise(latex.Issue{Severity: "warning", Message: "pdftex not detected - exiting."}, "main.tex", "")
	if !strings.Contains(a.Explanation, "Pode ignorar") {
		t.Fatalf("%+v", a)
	}
	if a := Advise(latex.Issue{Severity: "warning", Message: "Algo estranho."}, "main.tex", ""); !strings.Contains(a.Explanation, "não impede o PDF") {
		t.Fatalf("%+v", a)
	}
}
