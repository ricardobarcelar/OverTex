package latex

import "testing"

func TestS07_InMath(t *testing.T) {
	cases := map[string]bool{
		"texto ":                    false,
		"texto $x + ":               true,
		"texto $x$ e ":              false,
		"custo de R\\$ 5 e ":        false,
		"$$ a + ":                   true,
		"\\[ a":                     true,
		"\\[ a \\] b":               false,
		"\\( a":                     true,
		"\\begin{equation}\n  E = ": true,
		"\\begin{equation}\nE\n\\end{equation}\n": false,
		"\\begin{align*}\n a &= ":                 true,
		"\\begin{itemize}\n\\item ":               false,
		"% $ comentário\nTexto ":                  false,
	}
	for in, want := range cases {
		if got := InMath(in); got != want {
			t.Errorf("%q: %v (quer %v)", in, got, want)
		}
	}
}

func TestSymbols(t *testing.T) {
	g := Symbols()
	if len(g) < 6 || g[0].Symbols[0].Latex != `\alpha` {
		t.Fatal(g[0])
	}
	found := false
	for _, grp := range g {
		for _, s := range grp.Symbols {
			if s.Latex == `\mathbb{R}` && s.Package == "amssymb" {
				found = true
			}
		}
	}
	if !found {
		t.Error("ℝ sem amssymb")
	}
}
