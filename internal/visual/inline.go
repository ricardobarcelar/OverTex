package visual

import (
	"errors"
	"strings"
)

var errComplex = errors.New("trecho LaTeX avançado")

var citeCmds = map[string]bool{
	"cite": true, "citep": true, "citet": true, "citealp": true, "citealt": true, "citeonline": true,
	"citeauthor": true, "citeyear": true, "textcite": true, "parencite": true, "autocite": true,
	"footcite": true, "Textcite": true, "Parencite": true, "Cite": true, "Citet": true, "Citep": true,
}

var refCmds = map[string]bool{"ref": true, "eqref": true, "autoref": true, "cref": true, "Cref": true, "pageref": true, "nameref": true}

var markCmds = map[string]string{"textbf": "bold", "textit": "italic", "emph": "emph", "texttt": "code"}

// comandos que aparecem dentro do texto (linha com eles é parágrafo)
var inlineCmds = map[string]bool{
	"textbf": true, "textit": true, "emph": true, "texttt": true, "underline": true, "textsc": true,
	"footnote": true, "url": true, "href": true, "mbox": true, "ldots": true, "dots": true, "LaTeX": true,
	"TeX": true, "noindent": false, "textsuperscript": true, "textsubscript": true, "sout": true,
}

// typo: forma LaTeX ↔ caractere mostrado no editor visual.
var typoIn = strings.NewReplacer("``", "“", "''", "”", "---", "—", "--", "–")
var typoOut = strings.NewReplacer("“", "``", "”", "''", "—", "---", "–", "--", "…", `\ldots{}`, "‘", "`", "’", "'", " ", "~")

// readGroup lê {…} ou […] balanceado a partir de s[i]; devolve índice após o fechamento.
func readGroup(s string, i int) (int, bool) {
	open, close := s[i], byte('}')
	if open == '[' {
		close = ']'
	}
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case '{':
			depth++
		case '}':
			if close == '}' {
				depth--
				if depth == 0 {
					return j + 1, true
				}
			} else {
				depth--
			}
		case ']':
			if close == ']' && depth == 0 {
				return j + 1, true
			}
		case '%':
			return 0, false
		}
		if open == '[' && depth < 0 {
			return 0, false
		}
	}
	return 0, false
}

// readCmd lê o nome de comando em s[i] (após '\'); devolve fim do nome.
func readCmd(s string, i int) int {
	j := i
	for j < len(s) && (s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] == '@') {
		j++
	}
	return j
}

// readArgs consome [..] e {..} colados; devolve o fim.
func readArgs(s string, i int) (int, bool) {
	for i < len(s) && (s[i] == '[' || s[i] == '{') {
		e, ok := readGroup(s, i)
		if !ok {
			return 0, false
		}
		i = e
	}
	return i, true
}

// parseInline converte texto de parágrafo em nós inline.
func parseInline(s string, marks []string) ([]Node, error) {
	var out []Node
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			out = append(out, text(typoIn.Replace(buf.String()), marks))
			buf.Reset()
		}
	}
	add := func(n Node) {
		flush()
		out = append(out, n)
	}
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			j := i
			for j < len(s) && strings.IndexByte(" \t\n\r", s[j]) >= 0 {
				j++
			}
			if strings.Count(s[i:j], "\n") > 1 {
				return nil, errComplex // parágrafo dentro de argumento
			}
			buf.WriteByte(' ')
			i = j
		case c == '~':
			buf.WriteString(" ")
			i++
		case c == '%' || c == '&' || c == '#' || c == '^' || c == '_' || c == '}':
			return nil, errComplex
		case c == '$':
			if i+1 < len(s) && s[i+1] == '$' {
				return nil, errComplex
			}
			j := i + 1
			for j < len(s) && (s[j] != '$' || s[j-1] == '\\') {
				j++
			}
			if j >= len(s) {
				return nil, errComplex
			}
			add(Node{Type: "math", Attrs: map[string]any{"tex": s[i+1 : j], "delim": "$"}})
			i = j + 1
		case c == '{':
			e, ok := readGroup(s, i)
			if !ok {
				return nil, errComplex
			}
			add(Node{Type: "rawinline", Attrs: map[string]any{"src": s[i:e]}})
			i = e
		case c == '\\':
			if i+1 >= len(s) {
				return nil, errComplex
			}
			n := s[i+1]
			switch {
			case strings.IndexByte("%&_#${}", n) >= 0:
				buf.WriteByte(n)
				i += 2
			case n == '\\':
				if i+2 < len(s) && (s[i+2] == '*' || s[i+2] == '[') {
					return nil, errComplex
				}
				add(Node{Type: "hard_break"})
				i += 2
			case n == '(':
				j := strings.Index(s[i+2:], `\)`)
				if j < 0 {
					return nil, errComplex
				}
				add(Node{Type: "math", Attrs: map[string]any{"tex": s[i+2 : i+2+j], "delim": `\(`}})
				i += 2 + j + 2
			case n == '[' || n == ')' || n == ']':
				return nil, errComplex
			case readCmd(s, i+1) == i+1: // \, \; \' etc.
				e := i + 2
				if strings.IndexByte("'`^\"~=.", n) >= 0 && e < len(s) {
					if s[e] == '{' {
						g, ok := readGroup(s, e)
						if !ok {
							return nil, errComplex
						}
						e = g
					} else {
						e++
					}
				}
				add(Node{Type: "rawinline", Attrs: map[string]any{"src": s[i:e]}})
				i = e
			default:
				ne := readCmd(s, i+1)
				name := s[i+1 : ne]
				if name == "begin" || name == "end" || name == "item" || name == "par" {
					return nil, errComplex
				}
				if m, ok := markCmds[name]; ok && ne < len(s) && s[ne] == '{' {
					e, ok := readGroup(s, ne)
					if !ok {
						return nil, errComplex
					}
					inner, err := parseInline(s[ne+1:e-1], append(append([]string{}, marks...), m))
					if err != nil {
						return nil, err
					}
					flush()
					out = append(out, inner...)
					i = e
					continue
				}
				if citeCmds[name] || refCmds[name] {
					j := ne
					if j < len(s) && s[j] == '*' {
						j++
					}
					optStart := j
					for j < len(s) && s[j] == '[' {
						e, ok := readGroup(s, j)
						if !ok {
							return nil, errComplex
						}
						j = e
					}
					if j < len(s) && s[j] == '{' {
						e, ok := readGroup(s, j)
						if ok && !strings.ContainsAny(s[j+1:e-1], `{}\`) {
							if citeCmds[name] {
								add(Node{Type: "cite", Attrs: map[string]any{"cmd": s[i+1 : optStart], "opts": s[optStart:j], "keys": s[j+1 : e-1]}})
								i = e
								continue
							}
							if optStart == j {
								add(Node{Type: "ref", Attrs: map[string]any{"cmd": s[i+1 : optStart], "key": s[j+1 : e-1]}})
								i = e
								continue
							}
						}
					}
				}
				j := ne
				if j < len(s) && s[j] == '*' {
					j++
				}
				e, ok := readArgs(s, j)
				if !ok {
					return nil, errComplex
				}
				add(Node{Type: "rawinline", Attrs: map[string]any{"src": s[i:e]}})
				i = e
			}
		default:
			buf.WriteByte(c)
			i++
		}
	}
	flush()
	// espaços nas pontas do parágrafo não contam
	if len(out) > 0 && out[0].Type == "text" {
		out[0].Text = strings.TrimLeft(out[0].Text, " ")
	}
	if n := len(out); n > 0 && out[n-1].Type == "text" {
		out[n-1].Text = strings.TrimRight(out[n-1].Text, " ")
	}
	var clean []Node
	for _, n := range out {
		if n.Type != "text" || n.Text != "" {
			clean = append(clean, n)
		}
	}
	return clean, nil
}

var orderMarks = []string{"bold", "italic", "emph", "code"}
var markOpen = map[string]string{"bold": `\textbf{`, "italic": `\textit{`, "emph": `\emph{`, "code": `\texttt{`}

// renderInline gera LaTeX de nós inline (marcas viram \textbf{…} etc.).
func renderInline(ns []Node) string {
	var b strings.Builder
	var open []string
	has := func(n Node, m string) bool {
		for _, x := range n.Marks {
			if x.Type == m {
				return true
			}
		}
		return false
	}
	for _, n := range ns {
		// fecha marcas que o nó não tem (e as abertas depois delas)
		keep := 0
		for keep < len(open) && has(n, open[keep]) {
			keep++
		}
		for len(open) > keep {
			b.WriteByte('}')
			open = open[:len(open)-1]
		}
		for _, m := range orderMarks {
			if has(n, m) && !contains(open, m) {
				b.WriteString(markOpen[m])
				open = append(open, m)
			}
		}
		switch n.Type {
		case "text":
			b.WriteString(escapeText(n.Text))
		case "hard_break":
			b.WriteString("\\\\\n")
		case "math":
			if n.str("delim") == `\(` {
				b.WriteString(`\(` + n.str("tex") + `\)`)
			} else {
				b.WriteString("$" + n.str("tex") + "$")
			}
		case "cite":
			b.WriteString(`\` + n.str("cmd") + n.str("opts") + "{" + n.str("keys") + "}")
		case "ref":
			b.WriteString(`\` + n.str("cmd") + "{" + n.str("key") + "}")
		case "rawinline":
			b.WriteString(n.str("src"))
		}
	}
	for range open {
		b.WriteByte('}')
	}
	return b.String()
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// escapeText escapa texto digitado no editor visual.
func escapeText(s string) string {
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
		case '\n':
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	return typoOut.Replace(b.String())
}

// ParseInline converte um trecho para inserir no meio do texto; se for
// complexo, vira um único nó de LaTeX bruto.
func ParseInline(src string) []Node {
	ns, err := parseInline(src, nil)
	if err != nil || len(ns) == 0 {
		return []Node{{Type: "rawinline", Attrs: map[string]any{"src": src}}}
	}
	return ns
}
