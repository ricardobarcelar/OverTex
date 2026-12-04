package snippets

import (
	"fmt"
	"strconv"
	"strings"
)

// FigureSpec descreve a figura montada no assistente (S06).
type FigureSpec struct {
	Path      string  `json:"path"`  // relativo à pasta do arquivo principal
	Width     float64 `json:"width"` // fração da linha (0–1]; 0 = 0.8
	Caption   string  `json:"caption"`
	Label     string  `json:"label"`
	Source    string  `json:"source"`
	Placement string  `json:"placement"`
	ABNT      bool    `json:"abnt"` // legenda acima + \fonte{} (NBR 14724)
}

// Figure gera o ambiente figure.
func Figure(s FigureSpec) (Snippet, error) {
	if strings.TrimSpace(s.Path) == "" {
		return Snippet{}, fmt.Errorf("escolha uma imagem")
	}
	if s.Width <= 0 || s.Width > 1 {
		s.Width = 0.8
	}
	if s.Placement == "" {
		s.Placement = "htbp"
	}
	width := strconv.FormatFloat(s.Width, 'f', -1, 64)
	if width == "1" {
		width = ""
	}
	label := s.Label
	if label != "" && !strings.Contains(label, ":") {
		label = "fig:" + Slug(label)
	}
	var lines []string
	add := func(l string) { lines = append(lines, "  "+l) }
	capLines := func() {
		if s.Caption != "" {
			add(`\caption{` + EscapeText(s.Caption) + `}`)
		}
		if label != "" {
			add(`\label{` + label + `}`)
		}
	}
	add(`\centering`)
	if s.ABNT {
		capLines()
	}
	add(`\includegraphics[width=` + width + `\linewidth]{` + s.Path + `}`)
	if !s.ABNT {
		capLines()
	}
	if src := strings.TrimSpace(s.Source); src != "" {
		if s.ABNT {
			add(`\fonte{` + Escape(src) + `}`)
		} else {
			add(`{\footnotesize Fonte: ` + Escape(src) + `}`)
		}
	}
	out := `\begin{figure}[` + s.Placement + "]\n" + strings.Join(lines, "\n") + "\n" + `\end{figure}` + "\n"
	return Snippet{Latex: out, Packages: []string{"graphicx"}}, nil
}
