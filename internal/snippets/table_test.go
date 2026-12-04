package snippets

import (
	"strings"
	"testing"
)

func rows(t ...[]string) [][]Cell {
	var out [][]Cell
	for _, r := range t {
		var row []Cell
		for _, c := range r {
			row = append(row, Cell{Text: c})
		}
		out = append(out, row)
	}
	return out
}

func mustTable(t *testing.T, s TableSpec) Snippet {
	t.Helper()
	out, err := Table(s)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func has(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("faltou %q em:\n%s", w, got)
		}
	}
}

func TestS05_CA1_Booktabs(t *testing.T) {
	s := mustTable(t, TableSpec{Rows: rows([]string{"Nome", "Idade"}, []string{"Ana", "30"}, []string{"Bia", "25"}), Header: true, Align: []string{"l", "c"}})
	has(t, s.Latex, `\toprule`, `\midrule`, `\bottomrule`, `\textbf{Nome} & \textbf{Idade} \\`, `\begin{tabular}{lc}`, `Ana & 30 \\`)
	if s.Packages[0] != "booktabs" {
		t.Errorf("pacotes: %v", s.Packages)
	}
}

func TestS05_CA2_Grid(t *testing.T) {
	s := mustTable(t, TableSpec{Rows: rows([]string{"a", "b"}, []string{"c", "d"}), Style: "grid", Align: []string{"c", "c"}})
	has(t, s.Latex, `{|c|c|}`)
	if n := strings.Count(s.Latex, `\hline`); n != 3 {
		t.Errorf("esperava 3 \\hline, veio %d:\n%s", n, s.Latex)
	}
}

func TestS05_CA3_Escape(t *testing.T) {
	s := mustTable(t, TableSpec{Rows: rows([]string{"50% & R$"})})
	has(t, s.Latex, `50\% \& R\$`)
}

func TestS05_CA4_Longtable(t *testing.T) {
	s := mustTable(t, TableSpec{Rows: rows([]string{"h"}, []string{"x"}), Header: true, Kind: "longtable", Caption: "Dados"})
	has(t, s.Latex, `\begin{longtable}`, `\caption{Dados} \\`, `\endfirsthead`, `\endhead`)
	if strings.Contains(s.Latex, `\begin{table}`) {
		t.Error("longtable não deve ficar em table flutuante")
	}
}

func TestS05_CA5_Multicolumn(t *testing.T) {
	r := rows([]string{"Grupo", "", "Total"}, []string{"a", "b", "c"})
	r[0][0].ColSpan = 2
	s := mustTable(t, TableSpec{Rows: r, Align: []string{"c", "c", "c"}})
	has(t, s.Latex, `\multicolumn{2}{c}{Grupo} & Total \\`, `a & b & c \\`)
}

func TestS05_Multirow(t *testing.T) {
	r := rows([]string{"A", "1"}, []string{"", "2"})
	r[0][0].RowSpan = 2
	s := mustTable(t, TableSpec{Rows: r, Style: "grid", Align: []string{"c", "c"}})
	has(t, s.Latex, `\multirow{2}{*}{A} & 1 \\`, `\cline{2-2}`, ` & 2 \\`)
	if s.Packages[len(s.Packages)-1] != "multirow" {
		t.Errorf("pacotes: %v", s.Packages)
	}
}

func TestS05_CA8_CaptionLabel(t *testing.T) {
	s := mustTable(t, TableSpec{Rows: rows([]string{"x"}), Caption: "Resultados", Label: "Resultados Finais", Source: "Autor", ABNT: true})
	has(t, s.Latex, `\caption{Resultados}`, `\label{tab:resultados-finais}`, `\fonte{Autor}`)
}

func TestTabularx(t *testing.T) {
	s := mustTable(t, TableSpec{Rows: rows([]string{"a", "b"}), Kind: "tabularx", Align: []string{"l", "j"}})
	has(t, s.Latex, `\begin{tabularx}{\linewidth}{>{\raggedright\arraybackslash}XX}`)
}

func TestSlug(t *testing.T) {
	if got := Slug("Minha Dissertação  2026!"); got != "minha-dissertacao-2026" {
		t.Error(got)
	}
}
