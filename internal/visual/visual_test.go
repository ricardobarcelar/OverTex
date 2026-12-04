package visual

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"overtex/internal/snippets"
	"overtex/internal/testkit"
)

// viaJSON simula a ida ao navegador (ProseMirror devolve o mesmo JSON).
func viaJSON(t *testing.T, n Node) Node {
	t.Helper()
	b, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	var out Node
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

const sample = `\documentclass{article}
\usepackage{amsmath}
\begin{document}
\maketitle

% comentário
\section{Introdução}\label{sec:intro}
Texto com \textbf{negrito}, \emph{ênfase} e $x^2$, citando \cite[p.~3]{silva2020}
e a Figura~\ref{fig:a}. Custa 50\% e ` + "``" + `aspas'' --- fim.

Outro parágrafo\footnote{nota}.
\begin{itemize}
  \item Um \textit{item}
  \item Dois
\end{itemize}

\begin{equation}
  E = mc^2
  \label{eq:e}
\end{equation}

\begin{tabular}{|l|c|}
x & y \\
\end{tabular}

\input{capitulos/intro}
Texto % com comentário
\end{document}
`

func TestS09_CA1_IdaEVoltaSemEdicao(t *testing.T) {
	cases := map[string]string{"sample": sample, "vazio": "", "branco": "\n\n", "capitulo": "\n\\chapter{A}\n\nTexto.\n"}
	_ = filepath.WalkDir(filepath.Join(testkit.Root(), "testdata", "templates"), func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".tex") {
			b, _ := os.ReadFile(p)
			cases[p] = string(b)
		}
		return nil
	})
	for name, src := range cases {
		got := Render(viaJSON(t, Parse(src)))
		if got != src {
			t.Errorf("%s: ida e volta mudou o texto:\n%q\n---\n%q", name, src, got)
		}
	}
}

func types(d Node) string {
	var ts []string
	for _, n := range d.Content {
		ts = append(ts, n.Type)
	}
	return strings.Join(ts, " ")
}

func TestS09_Blocos(t *testing.T) {
	d := Parse(sample)
	want := "raw raw raw heading paragraph paragraph list equation table raw raw raw"
	if got := types(d); got != want {
		t.Fatalf("%s", got)
	}
	h := d.Content[3]
	if h.str("cmd") != "section" || h.str("label") != "sec:intro" || h.Content[0].Text != "Introdução" {
		t.Errorf("%+v", h)
	}
	p := d.Content[4]
	var kinds []string
	for _, n := range p.Content {
		kinds = append(kinds, n.Type)
	}
	if strings.Join(kinds, ",") != "text,text,text,text,text,math,text,cite,text,ref,text" {
		t.Errorf("%v", kinds)
	}
	if !strings.Contains(p.Content[len(p.Content)-1].Text, "50% e “aspas” — fim.") {
		t.Errorf("%q", p.Content[len(p.Content)-1].Text)
	}
	if d.Content[11].str("label") != "Fim do documento" {
		t.Error(d.Content[11])
	}
	tab := d.Content[8].Attrs["spec"].(snippets.TableSpec)
	if tab.Style != "grid" || len(tab.Rows) != 1 || tab.Rows[0][1].Text != "y" {
		t.Errorf("%+v", tab)
	}
	if eq := d.Content[7].Attrs["spec"].(snippets.EquationSpec); eq.Body != "E = mc^2" || eq.Label != "eq:e" || eq.Mode != "numbered" {
		t.Errorf("%+v", eq)
	}
}

// edit altera o doc como o editor visual faria (via JSON).
func edit(t *testing.T, src string, f func(d *Node)) string {
	d := viaJSON(t, Parse(src))
	f(&d)
	return Render(viaJSON(t, d))
}

func TestS09_CA2_NegritoGeraTextbf(t *testing.T) {
	src := "\\section{A}\n\nPrimeiro parágrafo.\n\nSegundo   parágrafo\ncom quebra.\n"
	got := edit(t, src, func(d *Node) {
		p := &d.Content[2]
		p.Content = []Node{text("Segundo ", nil), text("parágrafo", []string{"bold"}), text(" com 100% & _x_ “ok”.", nil)}
	})
	want := "\\section{A}\n\nPrimeiro parágrafo.\n\nSegundo \\textbf{parágrafo} com 100\\% \\& \\_x\\_ ``ok''.\n"
	if got != want {
		t.Errorf("\n%q\n%q", got, want)
	}
}

func TestS09_EdicoesDeBloco(t *testing.T) {
	src := "Um.\n\\begin{itemize}\n  \\item a\n\\end{itemize}\nDois.\n"
	// novo parágrafo depois do 1º e item novo na lista
	got := edit(t, src, func(d *Node) {
		nova := Node{Type: "paragraph", Content: []Node{text("Novo", []string{"italic", "bold"})}}
		d.Content = append([]Node{d.Content[0], nova}, d.Content[1:]...)
		l := &d.Content[2]
		l.Content = append(l.Content, Node{Type: "list_item", Content: []Node{text("b", nil)}})
	})
	want := "Um.\n\n\\textbf{\\textit{Novo}}\n\n\\begin{itemize}\n  \\item a\n  \\item b\n\\end{itemize}\nDois.\n"
	if got != want {
		t.Errorf("\n%q\n%q", got, want)
	}
	// título editado mantém rótulo
	got = edit(t, "\\section{A}\\label{sec:a}\nx\n", func(d *Node) { d.Content[0].Content[0].Text = "B" })
	if got != "\\section{B}\n\\label{sec:a}\nx\n" {
		t.Errorf("%q", got)
	}
	// parágrafo apagado some sem deixar linhas sobrando
	got = edit(t, "A.\n\nB.\n\nC.\n", func(d *Node) { d.Content[1].Content = nil })
	if got != "A.\n\nC.\n" {
		t.Errorf("%q", got)
	}
}

func TestS09_CA3_TabelaDoAssistenteVolta(t *testing.T) {
	specs := []snippets.TableSpec{
		{Rows: [][]snippets.Cell{{{Text: "Nome"}, {Text: "Valor (%)"}}, {{Text: "a_b"}, {Text: "1"}}}, Align: []string{"l", "c"}, Header: true, Caption: "Dados & mais", Label: "tab:d", Source: "Autor", ABNT: true},
		{Rows: [][]snippets.Cell{{{Text: "A", ColSpan: 2}, {}}, {{Text: "x", RowSpan: 2}, {Text: "1"}}, {{}, {Text: "2"}}}, Align: []string{"c", "r"}, Style: "grid", Caption: "Mescla"},
		{Rows: [][]snippets.Cell{{{Text: "H"}}, {{Text: "v"}}}, Align: []string{"j"}, Header: true, Kind: "tabularx", Style: "plain", Source: "Eu"},
		{Rows: [][]snippets.Cell{{{Text: "H"}, {Text: "I"}}, {{Text: "v"}, {Text: "w"}}}, Align: []string{"l", "r"}, Header: true, Kind: "longtable", Caption: "Longa", Label: "tab:l"},
	}
	for i, sp := range specs {
		s, err := snippets.Table(sp)
		if err != nil {
			t.Fatal(err)
		}
		d := Parse(s.Latex)
		if d.Content[0].Type != "table" {
			t.Fatalf("%d: %s\n%s", i, types(d), s.Latex)
		}
		back := d.Content[0].Attrs["spec"].(snippets.TableSpec)
		again, _ := snippets.Table(back)
		if again.Latex != s.Latex {
			t.Errorf("%d: regenerada difere:\n%s\n---\n%s", i, s.Latex, again.Latex)
		}
	}
}

func TestS09_FiguraEEquacaoDoAssistente(t *testing.T) {
	for _, sp := range []snippets.FigureSpec{
		{Path: "figuras/a.png", Width: 0.5, Caption: "Gráfico", Label: "fig:g", Source: "Autor", ABNT: true},
		{Path: "b.jpg", Width: 1, Caption: "Foto"},
	} {
		s, _ := snippets.Figure(sp)
		d := Parse(s.Latex)
		if d.Content[0].Type != "figure" {
			t.Fatalf("%s\n%s", types(d), s.Latex)
		}
		again, _ := snippets.Figure(d.Content[0].Attrs["spec"].(snippets.FigureSpec))
		if again.Latex != s.Latex {
			t.Errorf("\n%s---\n%s", s.Latex, again.Latex)
		}
	}
	for _, sp := range []snippets.EquationSpec{
		{Mode: "numbered", Body: `\frac{a}{b}`, Label: "eq:f"},
		{Mode: "unnumbered", Body: "x = 1"},
		{Mode: "align", Body: "a &= b\nc &= d", Label: "eq:s"},
	} {
		s, _ := snippets.Equation(sp)
		d := Parse(s.Latex)
		again, _ := snippets.Equation(d.Content[0].Attrs["spec"].(snippets.EquationSpec))
		if again.Latex != s.Latex {
			t.Errorf("\n%s---\n%s", s.Latex, again.Latex)
		}
	}
}

func TestS09_CA4_DesconhecidoViraBruto(t *testing.T) {
	src := "\\begin{tikzpicture}\n\\draw (0,0) -- (1,1);\n\\end{tikzpicture}\nTexto \\comandoX[a]{b} fim.\n\n\\begin{itemize}\n\\item a\n\\begin{enumerate}\\item b\\end{enumerate}\n\\end{itemize}\n"
	d := Parse(src)
	if types(d) != "raw paragraph raw" {
		t.Fatal(types(d))
	}
	if d.Content[1].Content[1].Type != "rawinline" || d.Content[1].Content[1].str("src") != `\comandoX[a]{b}` {
		t.Errorf("%+v", d.Content[1].Content)
	}
	// editar o parágrafo preserva o comando desconhecido
	got := edit(t, src, func(d *Node) { d.Content[1].Content[0].Text = "Novo " })
	if !strings.Contains(got, "Novo \\comandoX[a]{b} fim.") || !strings.HasPrefix(got, "\\begin{tikzpicture}\n\\draw (0,0) -- (1,1);\n\\end{tikzpicture}\n") {
		t.Errorf("%q", got)
	}
}

func TestS09_Container(t *testing.T) {
	src := "\\begin{resumo}[Abstract]\n\\begin{otherlanguage*}{english}\nThis is it.\n\\end{otherlanguage*}\n\\end{resumo}\n\n\\begin{quote}\nUm.\n\nDois.\n\\end{quote}\n"
	d := Parse(src)
	if types(d) != "container container" || types(d.Content[0]) != "container" || types(d.Content[1]) != "paragraph paragraph" {
		t.Fatal(types(d), types(d.Content[0]), types(d.Content[1]))
	}
	if got := Render(viaJSON(t, d)); got != src {
		t.Errorf("%q", got)
	}
	got := edit(t, src, func(d *Node) {
		q := &d.Content[1]
		q.Content[1].Content[0].Text = "Três."
		d.Content[0].Content[0].Content[0].Content[0].Text = "Changed."
	})
	want := "\\begin{resumo}[Abstract]\n\\begin{otherlanguage*}{english}\nChanged.\n\\end{otherlanguage*}\n\\end{resumo}\n\n\\begin{quote}\nUm.\n\nTrês.\n\\end{quote}\n"
	if got != want {
		t.Errorf("\n%q\n%q", got, want)
	}
}
