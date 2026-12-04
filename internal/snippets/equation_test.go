package snippets

import "testing"

func TestS07_Equation(t *testing.T) {
	s, _ := Equation(EquationSpec{Mode: "numbered", Body: `E = mc^2`, Label: "energia"})
	if s.Latex != "\\begin{equation}\n  E = mc^2\n  \\label{eq:energia}\n\\end{equation}\n" || s.Packages[0] != "amsmath" {
		t.Errorf("%q", s.Latex)
	}
	s, _ = Equation(EquationSpec{Mode: "inline", Body: "a^2 +\n b^2"})
	if s.Latex != "$a^2 + b^2$" {
		t.Errorf("%q", s.Latex)
	}
	s, _ = Equation(EquationSpec{Mode: "unnumbered", Body: `x`})
	if s.Latex != "\\begin{equation*}\n  x\n\\end{equation*}\n" {
		t.Errorf("%q", s.Latex)
	}
	// CA5
	s, _ = Equation(EquationSpec{Mode: "align", Body: "y = a\nz = b \\\\\n\nw &\\leq c"})
	want := "\\begin{align}\n  y &= a \\\\\n  z &= b \\\\\n  w &\\leq c\n\\end{align}\n"
	if s.Latex != want {
		t.Errorf("%q\n%q", s.Latex, want)
	}
	if _, err := Equation(EquationSpec{Body: "  "}); err == nil {
		t.Error("vazio aceito")
	}
}
