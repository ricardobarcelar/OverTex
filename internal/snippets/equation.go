package snippets

import (
	"fmt"
	"strings"
)

// EquationSpec descreve a equação montada no assistente (S07).
type EquationSpec struct {
	Mode  string `json:"mode"` // inline | numbered | unnumbered | align
	Body  string `json:"body"` // LaTeX da fórmula (align: uma linha por linha)
	Label string `json:"label"`
}

// Equation gera o LaTeX da equação.
func Equation(s EquationSpec) (Snippet, error) {
	body := strings.TrimSpace(s.Body)
	if body == "" {
		return Snippet{}, fmt.Errorf("escreva a fórmula")
	}
	label := s.Label
	if label != "" && !strings.Contains(label, ":") {
		label = "eq:" + Slug(label)
	}
	pk := []string{"amsmath"}
	lbl := ""
	if label != "" {
		lbl = "\n  \\label{" + label + "}"
	}
	switch s.Mode {
	case "inline":
		return Snippet{Latex: "$" + strings.Join(strings.Fields(body), " ") + "$", Packages: nil}, nil
	case "unnumbered":
		return Snippet{Latex: "\\begin{equation*}\n  " + indent(body) + "\n\\end{equation*}\n", Packages: pk}, nil
	case "align":
		var rows []string
		for _, l := range strings.Split(body, "\n") {
			l = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(l), `\\`))
			if l == "" {
				continue
			}
			if !strings.Contains(l, "&") {
				if i := strings.Index(l, "="); i >= 0 {
					l = strings.TrimSpace(l[:i]) + " &= " + strings.TrimSpace(l[i+1:])
				}
			}
			rows = append(rows, "  "+l)
		}
		out := "\\begin{align}\n" + strings.Join(rows, " \\\\\n") + lbl + "\n\\end{align}\n"
		return Snippet{Latex: out, Packages: pk}, nil
	default: // numbered
		return Snippet{Latex: "\\begin{equation}\n  " + indent(body) + lbl + "\n\\end{equation}\n", Packages: pk}, nil
	}
}

func indent(s string) string { return strings.ReplaceAll(s, "\n", "\n  ") }
