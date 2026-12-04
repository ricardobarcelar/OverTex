package visual

import (
	"strings"
	"testing"

	"overtex/internal/snippets"
)

const nested = "Antes.\n\\begin{enumerate}\n  \\item Um\n  \\begin{itemize}\n    \\item Um.a com $x$\n    \\item Um.b\n  \\end{itemize}\n  \\item Dois\n\\end{enumerate}\nDepois.\n"

func TestS16_CA1_ListaAninhadaIdaEVolta(t *testing.T) {
	d := Parse(nested)
	if types(d) != "paragraph list paragraph" {
		t.Fatalf("%s", types(d))
	}
	l := d.Content[1]
	if len(l.Content) != 2 || len(l.Content[0].Content) != 2 || l.Content[0].Content[1].Type != "list" || l.Content[0].Content[1].str("kind") != "itemize" {
		t.Fatalf("%+v", l)
	}
	if got := Render(viaJSON(t, d)); got != nested {
		t.Errorf("\n%q\n%q", got, nested)
	}
	// item com texto depois da sub-lista: continua bruto
	odd := "\\begin{itemize}\n  \\item A\n  \\begin{itemize}\n    \\item B\n  \\end{itemize}\n  texto solto\n\\end{itemize}\n"
	if types(Parse(odd)) != "raw" {
		t.Errorf("%s", types(Parse(odd)))
	}
}

func TestS16_CA2_EditaItemAninhado(t *testing.T) {
	got := edit(t, nested, func(d *Node) {
		sub := &d.Content[1].Content[0].Content[1]
		sub.Content[1].Content[0].Content = []Node{text("Novo", []string{"bold"})}
		// item novo no 2º nível
		sub.Content = append(sub.Content, Node{Type: "list_item", Content: []Node{{Type: "paragraph", Content: []Node{text("C", nil)}}}})
	})
	want := "Antes.\n\\begin{enumerate}\n  \\item Um\n  \\begin{itemize}\n    \\item Um.a com $x$\n    \\item \\textbf{Novo}\n    \\item C\n  \\end{itemize}\n  \\item Dois\n\\end{enumerate}\nDepois.\n"
	if got != want {
		t.Errorf("\n%q\n%q", got, want)
	}
}

func TestS16_CA3_TabelaComFormula(t *testing.T) {
	spec := snippets.TableSpec{
		Rows:  [][]snippets.Cell{{{Text: "Grandeza"}, {Text: "Valor"}}, {{Text: "$x^2$"}, {Text: "R$ 10"}}},
		Align: []string{"l", "c"}, Header: true, Caption: "Valores de $\\alpha$", Label: "tab:f",
	}
	s, err := snippets.Table(spec)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.Latex, "$x^2$ & R\\$ 10") || !strings.Contains(s.Latex, `\caption{Valores de $\alpha$}`) {
		t.Fatal(s.Latex)
	}
	d := Parse(s.Latex)
	if d.Content[0].Type != "table" {
		t.Fatalf("%s", types(d))
	}
	var got snippets.TableSpec
	decode(d.Content[0].Attrs["spec"], &got)
	if got.Rows[1][0].Text != "$x^2$" || got.Rows[1][1].Text != "R$ 10" || got.Caption != `Valores de $\alpha$` {
		t.Errorf("%+v", got)
	}
	if r := Render(viaJSON(t, d)); r != s.Latex {
		t.Errorf("\n%q\n%q", r, s.Latex)
	}
}

func TestS16_MathSpans(t *testing.T) {
	cases := map[string]string{
		"$x^2$":            "$x^2$",
		"R$ 10 e R$ 20":    "",
		"R$10 e R$20":      "",
		"a $f(x)$ e $y$ b": "$f(x)$|$y$",
		`custa \$5 e $z$`:  "$z$",
	}
	for in, want := range cases {
		var got []string
		for _, sp := range snippets.MathSpans(in) {
			got = append(got, in[sp[0]:sp[1]])
		}
		if strings.Join(got, "|") != want {
			t.Errorf("%q: %v", in, got)
		}
	}
}
