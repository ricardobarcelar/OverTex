// Package snippets gera LaTeX convencional a partir de especificações simples.
package snippets

import (
	"fmt"
	"strings"
)

// Cell é uma célula da grade. Células cobertas por mesclagem são ignoradas.
type Cell struct {
	Text    string `json:"text"`
	ColSpan int    `json:"colSpan,omitempty"` // >=1
	RowSpan int    `json:"rowSpan,omitempty"` // >=1
}

// TableSpec descreve a tabela montada no assistente.
type TableSpec struct {
	Rows      [][]Cell `json:"rows"`
	Align     []string `json:"align"`  // por coluna: l c r j
	Header    bool     `json:"header"` // 1ª linha é cabeçalho
	Style     string   `json:"style"`  // booktabs | grid | plain
	Kind      string   `json:"kind"`   // tabular | tabularx | longtable
	Caption   string   `json:"caption"`
	Label     string   `json:"label"`
	Source    string   `json:"source"`
	Placement string   `json:"placement"`
	ABNT      bool     `json:"abnt"` // usar \fonte{} do abnTeX2
}

// Snippet é o LaTeX gerado + pacotes necessários.
type Snippet struct {
	Latex    string   `json:"latex"`
	Packages []string `json:"packages"`
}

type origin struct{ r, c int }

// Table gera o LaTeX da tabela.
func Table(s TableSpec) (Snippet, error) {
	nr := len(s.Rows)
	if nr == 0 {
		return Snippet{}, fmt.Errorf("tabela vazia")
	}
	nc := 0
	for _, row := range s.Rows {
		if len(row) > nc {
			nc = len(row)
		}
	}
	if nc == 0 {
		return Snippet{}, fmt.Errorf("tabela sem colunas")
	}
	if s.Style == "" {
		s.Style = "booktabs"
	}
	if s.Kind == "" {
		s.Kind = "tabular"
	}
	if s.Placement == "" {
		s.Placement = "htbp"
	}
	grid := make([][]Cell, nr)
	for r := range grid {
		grid[r] = make([]Cell, nc)
		copy(grid[r], s.Rows[r])
		for c := range grid[r] {
			if grid[r][c].ColSpan < 1 {
				grid[r][c].ColSpan = 1
			}
			if grid[r][c].RowSpan < 1 {
				grid[r][c].RowSpan = 1
			}
		}
	}
	align := make([]string, nc)
	for c := range align {
		a := "l"
		if c < len(s.Align) && strings.Contains("lcrj", s.Align[c]) && s.Align[c] != "" {
			a = s.Align[c]
		}
		align[c] = a
	}

	// mapa de cobertura: cada posição aponta para a célula de origem
	owner := make([][]origin, nr)
	for r := range owner {
		owner[r] = make([]origin, nc)
		for c := range owner[r] {
			owner[r][c] = origin{-1, -1}
		}
	}
	multirow := false
	for r := 0; r < nr; r++ {
		for c := 0; c < nc; c++ {
			if owner[r][c].r >= 0 {
				continue
			}
			cell := grid[r][c]
			cs := min(cell.ColSpan, nc-c)
			rs := min(cell.RowSpan, nr-r)
			grid[r][c].ColSpan, grid[r][c].RowSpan = cs, rs
			if rs > 1 {
				multirow = true
			}
			for dr := 0; dr < rs; dr++ {
				for dc := 0; dc < cs; dc++ {
					if owner[r+dr][c+dc].r < 0 {
						owner[r+dr][c+dc] = origin{r, c}
					}
				}
			}
		}
	}

	var pk []string
	switch s.Style {
	case "booktabs":
		pk = append(pk, "booktabs")
	}
	switch s.Kind {
	case "tabularx":
		pk = append(pk, "tabularx")
	case "longtable":
		pk = append(pk, "longtable")
	}
	if multirow {
		pk = append(pk, "multirow")
	}

	isGrid := s.Style == "grid"
	colSpec := func(c int, a string) string {
		var t string
		switch {
		case s.Kind == "tabularx":
			t = map[string]string{
				"l": `>{\raggedright\arraybackslash}X`, "c": `>{\centering\arraybackslash}X`,
				"r": `>{\raggedleft\arraybackslash}X`, "j": "X",
			}[a]
		case a == "j":
			t = `p{4cm}`
		default:
			t = a
		}
		if isGrid {
			if c == 0 {
				return "|" + t + "|"
			}
			return t + "|"
		}
		return t
	}
	var spec strings.Builder
	for c, a := range align {
		spec.WriteString(colSpec(c, a))
	}
	mcAlign := func(c int) string {
		a := align[c]
		if a == "j" {
			a = "l"
		}
		if isGrid {
			if c == 0 {
				return "|" + a + "|"
			}
			return a + "|"
		}
		return a
	}

	rowLatex := func(r int) string {
		var parts []string
		for c := 0; c < nc; {
			o := owner[r][c]
			src := grid[o.r][o.c]
			cs := src.ColSpan
			text := ""
			if o.r == r { // célula de origem nesta linha
				text = EscapeText(src.Text)
				if s.Header && r == 0 && text != "" {
					text = `\textbf{` + text + `}`
				}
				if src.RowSpan > 1 {
					text = fmt.Sprintf(`\multirow{%d}{*}{%s}`, src.RowSpan, text)
				}
			}
			if cs > 1 {
				text = fmt.Sprintf(`\multicolumn{%d}{%s}{%s}`, cs, mcAlign(o.c), text)
			}
			parts = append(parts, text)
			c = o.c + cs
		}
		return strings.Join(parts, " & ") + ` \\`
	}

	// linha horizontal após a linha r no estilo grade (\cline se multirow continua)
	gridRule := func(r int) string {
		if r == nr-1 {
			return `\hline`
		}
		var segs []string
		start := -1
		for c := 0; c <= nc; c++ {
			open := c < nc && owner[r+1][c].r != r+1 // célula continua para baixo
			if c < nc && !open {
				if start < 0 {
					start = c
				}
				continue
			}
			if start >= 0 {
				segs = append(segs, fmt.Sprintf(`\cline{%d-%d}`, start+1, c))
				start = -1
			}
		}
		if len(segs) == 1 && segs[0] == fmt.Sprintf(`\cline{1-%d}`, nc) {
			return `\hline`
		}
		return strings.Join(segs, " ")
	}

	top, mid, bottom := "", "", ""
	switch s.Style {
	case "booktabs":
		top, mid, bottom = `\toprule`, `\midrule`, `\bottomrule`
	case "grid":
		top, mid, bottom = `\hline`, "", ""
	}

	var body []string
	headerRows := 0
	if s.Header {
		headerRows = 1
	}
	emit := func(r int) {
		body = append(body, rowLatex(r))
		if isGrid {
			body = append(body, gridRule(r))
		} else if r == headerRows-1 && mid != "" && r != nr-1 {
			body = append(body, mid)
		}
	}

	label := s.Label
	if label != "" && !strings.Contains(label, ":") {
		label = "tab:" + Slug(label)
	}
	source := ""
	if strings.TrimSpace(s.Source) != "" {
		if s.ABNT {
			source = `\fonte{` + Escape(s.Source) + `}`
		} else {
			source = `\par\smallskip{\footnotesize Fonte: ` + Escape(s.Source) + `}`
		}
	}

	var b strings.Builder
	w := func(indent int, line string) {
		if line == "" {
			return
		}
		b.WriteString(strings.Repeat("  ", indent) + line + "\n")
	}

	if s.Kind == "longtable" {
		w(0, `\begin{longtable}{`+spec.String()+`}`)
		if s.Caption != "" || label != "" {
			cap := ""
			if s.Caption != "" {
				cap = `\caption{` + EscapeText(s.Caption) + `}`
			}
			if label != "" {
				cap += `\label{` + label + `}`
			}
			w(1, cap+` \\`)
		}
		w(1, top)
		if s.Header {
			body = nil
			emit(0)
			head := body
			for _, l := range head {
				w(1, l)
			}
			w(1, `\endfirsthead`)
			w(1, top)
			for _, l := range head {
				w(1, l)
			}
			w(1, `\endhead`)
		} else {
			w(1, `\endhead`)
		}
		w(1, bottom)
		w(1, `\endlastfoot`)
		body = nil
		for r := headerRows; r < nr; r++ {
			emit(r)
		}
		for _, l := range body {
			w(1, l)
		}
		w(0, `\end{longtable}`)
		w(0, source)
		return Snippet{Latex: b.String(), Packages: pk}, nil
	}

	w(0, `\begin{table}[`+s.Placement+`]`)
	w(1, `\centering`)
	if s.Caption != "" {
		w(1, `\caption{`+EscapeText(s.Caption)+`}`)
	}
	if label != "" {
		w(1, `\label{`+label+`}`)
	}
	if s.Kind == "tabularx" {
		w(1, `\begin{tabularx}{\linewidth}{`+spec.String()+`}`)
	} else {
		w(1, `\begin{tabular}{`+spec.String()+`}`)
	}
	w(2, top)
	for r := 0; r < nr; r++ {
		emit(r)
	}
	for _, l := range body {
		w(2, l)
	}
	w(2, bottom)
	if s.Kind == "tabularx" {
		w(1, `\end{tabularx}`)
	} else {
		w(1, `\end{tabular}`)
	}
	w(1, source)
	w(0, `\end{table}`)
	return Snippet{Latex: b.String(), Packages: pk}, nil
}

// Escape escapa caracteres especiais do LaTeX em texto comum.
func Escape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\textbackslash{}`)
		case '&', '%', '$', '#', '_', '{', '}':
			b.WriteRune('\\')
			b.WriteRune(r)
		case '~':
			b.WriteString(`\textasciitilde{}`)
		case '^':
			b.WriteString(`\textasciicircum{}`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

var accents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "ê", "e", "è", "e", "ë", "e",
	"í", "i", "î", "i", "ì", "i", "ï", "i",
	"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ö", "o",
	"ú", "u", "û", "u", "ù", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

// Slug normaliza texto para nome de arquivo/rótulo (minúsculas, sem acento, hífens).
func Slug(s string) string {
	s = accents.Replace(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	dash := false
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// MathSpans acha fórmulas $…$ em texto (regra do pandoc: depois do $ de
// abertura não vem espaço; antes do de fechamento também não, e ele não é
// seguido de dígito). Assim "R$ 10" e "R$10 e R$20" continuam texto (S16).
func MathSpans(s string) [][2]int {
	var out [][2]int
	for i := 0; i < len(s); i++ {
		if s[i] != '$' || (i > 0 && s[i-1] == '\\') || i+1 >= len(s) || s[i+1] == ' ' || s[i+1] == '$' {
			continue
		}
		for j := i + 2; j < len(s); j++ {
			if s[j] != '$' || s[j-1] == ' ' || s[j-1] == '\\' {
				continue
			}
			if j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9' {
				continue
			}
			out = append(out, [2]int{i, j + 1})
			i = j
			break
		}
	}
	return out
}

// EscapeText escapa texto comum mas mantém fórmulas $…$ (células, legendas).
func EscapeText(s string) string {
	var b strings.Builder
	last := 0
	for _, sp := range MathSpans(s) {
		b.WriteString(Escape(s[last:sp[0]]))
		b.WriteString(s[sp[0]:sp[1]])
		last = sp[1]
	}
	b.WriteString(Escape(s[last:]))
	return b.String()
}
