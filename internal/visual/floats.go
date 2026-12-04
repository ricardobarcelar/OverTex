package visual

import (
	"regexp"
	"strconv"
	"strings"

	"overtex/internal/snippets"
)

var (
	captionRe   = regexp.MustCompile(`\\caption\{`)
	labelAnyRe  = regexp.MustCompile(`\\label\{([^{}]*)\}`)
	placementRe = regexp.MustCompile(`^\\begin\{(?:table|figure)\}(?:\[([a-zA-Z!]*)\])?`)
	fonteRe     = regexp.MustCompile(`\\fonte\{`)
	includeRe   = regexp.MustCompile(`\\includegraphics(?:\[width=([0-9.]*)\\(?:linewidth|textwidth)\])?\{([^{}]+)\}`)
	ruleRe      = regexp.MustCompile(`\\(?:toprule|midrule|bottomrule|hline|endfirsthead|endhead|endlastfoot|endfoot)\b|\\cline\{[^}]*\}|\\cmidrule(?:\([^)]*\))?\{[^}]*\}`)
	multiColRe  = regexp.MustCompile(`^\\multicolumn\{(\d+)\}\{[^{}]*\}\{`)
	multiRowRe  = regexp.MustCompile(`^\\multirow\{(\d+)\}\{\*\}\{`)
)

var unescaper = strings.NewReplacer(`\textbackslash{}`, `\`, `\textasciitilde{}`, "~", `\textasciicircum{}`, "^",
	`\&`, "&", `\%`, "%", `\$`, "$", `\#`, "#", `\_`, "_", `\{`, "{", `\}`, "}")

// plainText desfaz Escape; falha se sobrar LaTeX (aí o bloco fica bruto).
func plainText(s string) (string, bool) {
	// fórmulas $…$ ficam como estão (S16): troca por marcadores e devolve no fim
	spans := snippets.MathSpans(s)
	var maths []string
	if len(spans) > 0 {
		var b strings.Builder
		last := 0
		for i, sp := range spans {
			b.WriteString(s[last:sp[0]])
			b.WriteString("\x01" + strconv.Itoa(i) + "\x02")
			maths = append(maths, s[sp[0]:sp[1]])
			last = sp[1]
		}
		b.WriteString(s[last:])
		s = b.String()
	}
	out, ok := plainOnly(s)
	for i, m := range maths {
		out = strings.Replace(out, "\x01"+strconv.Itoa(i)+"\x02", m, 1)
	}
	return out, ok
}

func plainOnly(s string) (string, bool) {
	t := unescaper.Replace(strings.TrimSpace(s))
	probe := strings.NewReplacer(`\textbackslash{}`, "", `\textasciitilde{}`, "", `\textasciicircum{}`, "",
		`\&`, "", `\%`, "", `\$`, "", `\#`, "", `\_`, "", `\{`, "", `\}`, "").Replace(s)
	if strings.ContainsAny(probe, `\$%&{}^_~`) {
		return "", false
	}
	return strings.Join(strings.Fields(t), " "), true
}

// argAt lê o argumento {…} que começa em s[open] (open = índice do '{').
func argAt(s string, open int) (string, int, bool) {
	e, ok := readGroup(s, open)
	if !ok {
		return "", 0, false
	}
	return s[open+1 : e-1], e, true
}

// cutCmd extrai o argumento de um comando (1ª ocorrência) e remove-o de s.
func cutCmd(s string, re *regexp.Regexp) (string, string, bool, bool) {
	loc := re.FindStringIndex(s)
	if loc == nil {
		return s, "", false, true
	}
	arg, e, ok := argAt(s, loc[1]-1)
	if !ok {
		return s, "", true, false
	}
	return s[:loc[0]] + s[e:], arg, true, true
}

// splitTop divide s por sep fora de chaves.
func splitTop(s, sep string) []string {
	var out []string
	depth, last := 0, 0
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && strings.HasPrefix(s[i:], sep) && depth == 0:
			out = append(out, s[last:i])
			i += len(sep) - 1
			last = i + 1
		case s[i] == '\\':
			i++
		case s[i] == '{':
			depth++
		case s[i] == '}':
			depth--
		case !strings.HasPrefix(sep, `\`) && strings.HasPrefix(s[i:], sep) && depth == 0:
			out = append(out, s[last:i])
			i += len(sep) - 1
			last = i + 1
		}
	}
	return append(out, s[last:])
}

// parseColSpec lê "l c r", p{..}, X do tabularx e | (grade).
func parseColSpec(spec string) ([]string, bool, bool) {
	var al []string
	grid := strings.Contains(spec, "|")
	s := strings.ReplaceAll(spec, "|", "")
	for i := 0; i < len(s); {
		switch {
		case s[i] == ' ':
			i++
		case strings.IndexByte("lcr", s[i]) >= 0:
			al = append(al, string(s[i]))
			i++
		case s[i] == 'X':
			al = append(al, "j")
			i++
		case s[i] == 'p' && i+1 < len(s) && s[i+1] == '{':
			e, ok := readGroup(s, i+1)
			if !ok {
				return nil, false, false
			}
			al = append(al, "j")
			i = e
		case strings.HasPrefix(s[i:], `>{\raggedright\arraybackslash}X`):
			al = append(al, "l")
			i += len(`>{\raggedright\arraybackslash}X`)
		case strings.HasPrefix(s[i:], `>{\centering\arraybackslash}X`):
			al = append(al, "c")
			i += len(`>{\centering\arraybackslash}X`)
		case strings.HasPrefix(s[i:], `>{\raggedleft\arraybackslash}X`):
			al = append(al, "r")
			i += len(`>{\raggedleft\arraybackslash}X`)
		default:
			return nil, false, false
		}
	}
	return al, grid, len(al) > 0
}

// parseTable reconhece tabelas simples (as do assistente e parecidas).
func parseTable(src string) (snippets.TableSpec, bool) {
	spec := snippets.TableSpec{Placement: "htbp", Kind: "tabular"}
	s := src
	var ok, found bool
	if m := placementRe.FindStringSubmatch(strings.TrimSpace(s)); m != nil && m[1] != "" {
		spec.Placement = m[1]
	}
	// fonte
	if s, spec.Source, found, ok = cutCmd(s, fonteRe); !ok {
		return spec, false
	} else if found {
		spec.ABNT = true
	} else if s, spec.Source, ok = cutFootFonte(s); !ok {
		return spec, false
	}
	if s, spec.Caption, _, ok = cutCmd(s, captionRe); !ok {
		return spec, false
	}
	if lm := labelAnyRe.FindStringSubmatch(s); lm != nil {
		spec.Label = lm[1]
		s = strings.Replace(s, lm[0], "", 1)
	}
	var t bool
	if spec.Caption, t = plainText(spec.Caption); !t {
		return spec, false
	}
	if spec.Source, t = plainText(spec.Source); !t {
		return spec, false
	}
	// corpo tabular
	var colSpec, body string
	for _, k := range []struct{ kind, open string }{
		{"tabularx", `\begin{tabularx}{\linewidth}{`}, {"longtable", `\begin{longtable}{`}, {"tabular", `\begin{tabular}{`},
	} {
		i := strings.Index(s, k.open)
		if i < 0 {
			continue
		}
		cs, e, ok := argAt(s, i+len(k.open)-1)
		if !ok {
			return spec, false
		}
		end := strings.Index(s, `\end{`+k.kind+`}`)
		if end < e {
			return spec, false
		}
		spec.Kind, colSpec, body = k.kind, cs, s[e:end]
		outside := s[:i] + s[end+len(`\end{`+k.kind+`}`):]
		outside = strings.NewReplacer(`\begin{table}`, "", `\end{table}`, "", `\centering`, "", "["+spec.Placement+"]", "").Replace(outside)
		if strings.TrimSpace(outside) != "" {
			return spec, false
		}
		break
	}
	if colSpec == "" {
		return spec, false
	}
	align, grid, ok := parseColSpec(colSpec)
	if !ok {
		return spec, false
	}
	spec.Align = align
	switch {
	case grid:
		spec.Style = "grid"
	case strings.Contains(body, `\toprule`) || strings.Contains(body, `\hline`):
		spec.Style = "booktabs"
	default:
		spec.Style = "plain"
	}
	// longtable: cabeçalho repetido entre \endfirsthead e \endhead
	if spec.Kind == "longtable" {
		if i := strings.Index(body, `\endfirsthead`); i >= 0 {
			if j := strings.Index(body, `\endhead`); j > i {
				body = body[:i] + body[j:]
			}
		}
	}
	body = ruleRe.ReplaceAllString(body, "")
	var rows [][]snippets.Cell
	for _, r := range splitTop(body, `\\`) {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		var row []snippets.Cell
		for _, c := range splitTop(r, "&") {
			cell, ok := parseCell(strings.TrimSpace(c))
			if !ok {
				return spec, false
			}
			row = append(row, cell)
			for k := 1; k < cell.ColSpan; k++ {
				row = append(row, snippets.Cell{})
			}
		}
		if len(row) > len(align) {
			return spec, false
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return spec, false
	}
	// cabeçalho = 1ª linha toda em negrito
	header := true
	for _, c := range rows[0] {
		if c.Text != "" && !strings.HasPrefix(c.Text, "\x00b") {
			header = false
		}
	}
	for r := range rows {
		for c := range rows[r] {
			t := strings.TrimPrefix(rows[r][c].Text, "\x00b")
			if t != rows[r][c].Text && !(header && r == 0) {
				return spec, false // negrito fora do cabeçalho: deixa bruto
			}
			rows[r][c].Text = t
		}
	}
	spec.Header = header && len(rows) > 0
	spec.Rows = rows
	return spec, true
}

// parseCell lê \multicolumn, \multirow, \textbf (marcado com \x00b) e texto simples.
func parseCell(c string) (snippets.Cell, bool) {
	var cell snippets.Cell
	if m := multiColRe.FindStringSubmatch(c); m != nil {
		inner, e, ok := argAt(c, len(m[0])-1)
		if !ok || strings.TrimSpace(c[e:]) != "" {
			return cell, false
		}
		cell.ColSpan, _ = strconv.Atoi(m[1])
		c = strings.TrimSpace(inner)
	}
	if m := multiRowRe.FindStringSubmatch(c); m != nil {
		inner, e, ok := argAt(c, len(m[0])-1)
		if !ok || strings.TrimSpace(c[e:]) != "" {
			return cell, false
		}
		cell.RowSpan, _ = strconv.Atoi(m[1])
		c = strings.TrimSpace(inner)
	}
	bold := false
	if strings.HasPrefix(c, `\textbf{`) {
		inner, e, ok := argAt(c, len(`\textbf`))
		if ok && strings.TrimSpace(c[e:]) == "" {
			c, bold = inner, true
		}
	}
	t, ok := plainText(c)
	if !ok {
		return cell, false
	}
	if bold {
		t = "\x00b" + t
	}
	cell.Text = t
	return cell, true
}

// parseFigure reconhece figuras com uma imagem (as do assistente e parecidas).
func parseFigure(src string) (snippets.FigureSpec, bool) {
	spec := snippets.FigureSpec{Placement: "htbp"}
	s := strings.TrimSpace(src)
	if m := placementRe.FindStringSubmatch(s); m != nil && m[1] != "" {
		spec.Placement = m[1]
	}
	im := includeRe.FindStringSubmatchIndex(s)
	if im == nil || len(includeRe.FindAllString(s, -1)) != 1 {
		return spec, false
	}
	spec.Path = s[im[4]:im[5]]
	spec.Width = 1
	if im[2] >= 0 {
		if s[im[2]:im[3]] == "" {
			spec.Width = 1
		} else if w, err := strconv.ParseFloat(s[im[2]:im[3]], 64); err == nil && w > 0 && w <= 1 {
			spec.Width = w
		} else {
			return spec, false
		}
	} else {
		return spec, false
	}
	capAt := captionRe.FindStringIndex(s)
	spec.ABNT = capAt != nil && capAt[0] < im[0]
	s = s[:im[0]] + s[im[1]:]
	var ok, found bool
	if s, spec.Source, found, ok = cutCmd(s, fonteRe); !ok {
		return spec, false
	}
	if !found {
		if s, spec.Source, ok = cutFootFonte(s); !ok {
			return spec, false
		}
	}
	if s, spec.Caption, _, ok = cutCmd(s, captionRe); !ok {
		return spec, false
	}
	if lm := labelAnyRe.FindStringSubmatch(s); lm != nil {
		spec.Label = lm[1]
		s = strings.Replace(s, lm[0], "", 1)
	}
	var t bool
	if spec.Caption, t = plainText(spec.Caption); !t {
		return spec, false
	}
	if spec.Source, t = plainText(spec.Source); !t {
		return spec, false
	}
	rest := strings.NewReplacer(`\begin{figure}`, "", `\end{figure}`, "", `\centering`, "", "["+spec.Placement+"]", "").Replace(s)
	return spec, strings.TrimSpace(rest) == ""
}

// equationBlock: equation, equation*, align e \[ \].
func equationBlock(src string) Node {
	s := strings.TrimSpace(src)
	var mode, body string
	switch {
	case strings.HasPrefix(s, `\[`) && strings.HasSuffix(s, `\]`):
		mode, body = "unnumbered", s[2:len(s)-2]
	default:
		m := beginEnvRe.FindStringSubmatch(s)
		if m == nil || !strings.HasSuffix(s, `\end{`+m[1]+`}`) {
			return raw("Equação")
		}
		mode = map[string]string{"equation": "numbered", "equation*": "unnumbered", "align": "align"}[m[1]]
		body = s[len(m[0]) : len(s)-len(`\end{`+m[1]+`}`)]
	}
	spec := snippets.EquationSpec{Mode: mode}
	labels := labelAnyRe.FindAllStringSubmatch(body, -1)
	if len(labels) > 1 || strings.Contains(body, "%") || mode == "" {
		return raw("Equação")
	}
	if len(labels) == 1 {
		spec.Label = labels[0][1]
		body = strings.Replace(body, labels[0][0], "", 1)
	}
	var lines []string
	for _, l := range strings.Split(body, "\n") {
		l = strings.TrimSpace(l)
		if mode == "align" {
			l = strings.TrimSpace(strings.TrimSuffix(l, `\\`))
		}
		if l != "" {
			lines = append(lines, l)
		}
	}
	spec.Body = strings.Join(lines, "\n")
	if spec.Body == "" {
		return raw("Equação")
	}
	return Node{Type: "equation", Attrs: map[string]any{"spec": spec}}
}

// cutFootFonte extrai "{\footnotesize Fonte: …}" (com \par\smallskip opcional).
func cutFootFonte(s string) (string, string, bool) {
	const mark = `{\footnotesize Fonte: `
	i := strings.Index(s, mark)
	if i < 0 {
		return s, "", true
	}
	arg, e, ok := argAt(s, i)
	if !ok {
		return s, "", false
	}
	start := i
	if strings.HasSuffix(s[:i], `\par\smallskip`) {
		start -= len(`\par\smallskip`)
	}
	return s[:start] + s[e:], strings.TrimPrefix(arg, `\footnotesize Fonte: `), true
}
