package visual

import (
	"regexp"
	"strings"

	"overtex/internal/latex"
)

var (
	headingRe  = regexp.MustCompile(`^\\(part|chapter|section|subsection|subsubsection|paragraph)(\*?)\{`)
	labelRe    = regexp.MustCompile(`^\\label\{([^{}]*)\}$`)
	beginEnvRe = regexp.MustCompile(`^\\begin\{([^}]+)\}`)
)

var headingCmds = map[string]bool{"part": true, "chapter": true, "section": true, "subsection": true, "subsubsection": true, "paragraph": true}

// Parse converte um arquivo .tex no documento do editor visual.
func Parse(src string) Node {
	p := &parser{src: src, main: hasBeginDocument(src)}
	return p.run()
}

func hasBeginDocument(src string) bool {
	for _, l := range strings.Split(src, "\n") {
		if strings.Contains(latex.StripComment(l), `\begin{document}`) {
			return true
		}
	}
	return false
}

type parser struct {
	src    string
	main   bool
	inBody bool
	blocks []Node
}

// lineEnd devolve o índice do '\n' que termina a linha que começa em i (ou len).
func (p *parser) lineEnd(i int) int {
	if j := strings.IndexByte(p.src[i:], '\n'); j >= 0 {
		return i + j
	}
	return len(p.src)
}

// skipSep consome a quebra de linha e linhas em branco a partir de i (fim de linha).
func (p *parser) skipSep(i int) int {
	j := i
	for j < len(p.src) {
		k := j + 1
		e := p.lineEnd(k)
		if strings.TrimSpace(p.src[k:e]) == "" {
			if e == len(p.src) {
				return len(p.src)
			}
			j = e
			continue
		}
		return k
	}
	return j
}

func (p *parser) run() Node {
	doc := Node{Type: "doc", Attrs: map[string]any{"lead": ""}}
	i := 0
	// linhas em branco no início
	if strings.TrimSpace(p.src[:p.lineEnd(0)]) == "" {
		if p.lineEnd(0) == len(p.src) {
			doc.Attrs["lead"] = p.src
			return doc
		}
		i = p.skipSep(p.lineEnd(0))
		doc.Attrs["lead"] = p.src[:i]
	}
	for i < len(p.src) {
		end, n := p.block(i)
		n.Attrs["src"] = p.src[i:end]
		next := p.skipSep(end)
		n.Attrs["sep"] = p.src[end:next]
		if n.Type != "raw" {
			n.Attrs["h"] = hashOf(n)
		}
		p.blocks = append(p.blocks, n)
		i = next
	}
	doc.Content = p.blocks
	if doc.Content == nil {
		doc.Content = []Node{}
	}
	return doc
}

func raw(label string) Node {
	return Node{Type: "raw", Attrs: map[string]any{"label": label}}
}

// block reconhece o bloco que começa em i; devolve o fim (sem o '\n') e o nó.
func (p *parser) block(i int) (int, Node) {
	e := p.lineEnd(i)
	line := strings.TrimSpace(p.src[i:e])
	switch {
	case p.main && !p.inBody:
		// preâmbulo: até a linha do \begin{document}
		for j := i; j < len(p.src); {
			le := p.lineEnd(j)
			if strings.Contains(latex.StripComment(p.src[j:le]), `\begin{document}`) {
				p.inBody = true
				return le, raw("Preâmbulo (configurações do documento)")
			}
			if le == len(p.src) {
				break
			}
			j = le + 1
		}
		p.inBody = true
		return len(p.src), raw("Preâmbulo (configurações do documento)")
	case strings.HasPrefix(line, "%"):
		for {
			ne := e
			if ne >= len(p.src) {
				return e, raw("Comentário")
			}
			nl := strings.TrimSpace(p.src[ne+1 : p.lineEnd(ne+1)])
			if !strings.HasPrefix(nl, "%") {
				return e, raw("Comentário")
			}
			e = p.lineEnd(ne + 1)
		}
	case p.main && strings.HasPrefix(line, `\end{document}`):
		end := len(strings.TrimRight(p.src, " \t\r\n"))
		if end < e {
			end = e
		}
		return end, raw("Fim do documento")
	case beginEnvRe.MatchString(line):
		env := beginEnvRe.FindStringSubmatch(line)[1]
		end, ok := p.envEnd(i, env)
		if !ok {
			return len(p.src), raw("LaTeX")
		}
		return end, classifyEnv(env, p.src[i:end])
	case strings.HasPrefix(line, `\[`):
		j := strings.Index(p.src[i:], `\]`)
		if j < 0 {
			return e, raw("LaTeX")
		}
		end := p.lineEnd(i + j)
		return end, equationBlock(p.src[i:end])
	case headingRe.MatchString(line):
		if end, n, ok := p.heading(i); ok {
			return end, n
		}
		return e, raw("Título com opções")
	case commandOnly(line):
		return e, raw(commandLabel(line))
	}
	// parágrafo: até linha em branco ou início de outro bloco
	for e < len(p.src) {
		ns := e + 1
		ne := p.lineEnd(ns)
		nl := strings.TrimSpace(p.src[ns:ne])
		if nl == "" || startsBlock(nl, p.main) {
			break
		}
		e = ne
	}
	content, err := parseInline(p.src[i:e], nil)
	if err != nil {
		return e, raw("Texto com LaTeX avançado")
	}
	return e, Node{Type: "paragraph", Attrs: map[string]any{}, Content: content}
}

func startsBlock(line string, main bool) bool {
	return strings.HasPrefix(line, "%") || strings.HasPrefix(line, `\[`) || beginEnvRe.MatchString(line) ||
		headingRe.MatchString(line) || commandOnly(line) || (main && strings.HasPrefix(line, `\end{document}`))
}

// commandOnly: linha só com comando(s) de estrutura (\maketitle, \input{x}…).
func commandOnly(line string) bool {
	if !strings.HasPrefix(line, `\`) {
		return false
	}
	ne := readCmd(line, 1)
	name := line[1:ne]
	if name == "" || inlineCmds[name] || markCmds[name] != "" || citeCmds[name] || refCmds[name] {
		return false
	}
	j := ne
	if j < len(line) && line[j] == '*' {
		j++
	}
	e, ok := readArgs(line, j)
	if !ok {
		return false
	}
	rest := strings.TrimSpace(line[e:])
	return rest == "" || strings.HasPrefix(rest, "%") || strings.HasPrefix(rest, `\`) && !strings.HasPrefix(rest, `\\`)
}

func commandLabel(line string) string {
	name := line[1:readCmd(line, 1)]
	arg := ""
	if m := regexp.MustCompile(`\{([^{}]*)\}`).FindStringSubmatch(line); m != nil {
		arg = m[1]
	}
	switch name {
	case "input", "include":
		return "Arquivo incluído: " + arg
	case "maketitle":
		return "Título do documento"
	case "tableofcontents":
		return "Sumário"
	case "listoffigures":
		return "Lista de figuras"
	case "listoftables":
		return "Lista de tabelas"
	case "newpage", "clearpage", "cleardoublepage":
		return "Quebra de página"
	case "bibliography", "printbibliography":
		return "Referências bibliográficas"
	case "appendix", "apendices":
		return "Início dos apêndices"
	case "label":
		return "Rótulo: " + arg
	}
	return "Comando LaTeX"
}

// envEnd acha o \end{env} correspondente; devolve o fim da linha dele.
func (p *parser) envEnd(i int, env string) (int, bool) {
	b, e := `\begin{`+env+`}`, `\end{`+env+`}`
	depth := 0
	for j := i; j < len(p.src); {
		le := p.lineEnd(j)
		l := latex.StripComment(p.src[j:le])
		for k := 0; k < len(l); {
			switch {
			case strings.HasPrefix(l[k:], b):
				depth++
				k += len(b)
			case strings.HasPrefix(l[k:], e):
				depth--
				k += len(e)
				if depth == 0 {
					return le, true
				}
			default:
				k++
			}
		}
		if le == len(p.src) {
			break
		}
		j = le + 1
	}
	return 0, false
}

// heading: \section{Título} [\label{x}] (label na mesma linha ou na seguinte).
func (p *parser) heading(i int) (int, Node, bool) {
	e := p.lineEnd(i)
	line := strings.TrimSpace(p.src[i:e])
	m := headingRe.FindStringSubmatch(line)
	open := len(m[0]) - 1
	close, ok := readGroup(line, open)
	if !ok {
		return 0, Node{}, false
	}
	title, err := parseInline(line[open+1:close-1], nil)
	if err != nil {
		return 0, Node{}, false
	}
	n := Node{Type: "heading", Attrs: map[string]any{"cmd": m[1], "star": m[2] == "*", "label": ""}, Content: title}
	rest := strings.TrimSpace(line[close:])
	if rest != "" {
		lm := labelRe.FindStringSubmatch(rest)
		if lm == nil {
			return 0, Node{}, false
		}
		n.Attrs["label"] = lm[1]
		return e, n, true
	}
	if e < len(p.src) {
		ne := p.lineEnd(e + 1)
		if lm := labelRe.FindStringSubmatch(strings.TrimSpace(p.src[e+1 : ne])); lm != nil {
			n.Attrs["label"] = lm[1]
			return ne, n, true
		}
	}
	return e, n, true
}

// classifyEnv transforma um ambiente em bloco visual (ou bloco LaTeX bruto).
func classifyEnv(env, src string) Node {
	switch env {
	case "itemize", "enumerate":
		if n, ok := listBlock(env, src); ok {
			return n
		}
	case "table", "tabular", "tabularx", "longtable":
		if spec, ok := parseTable(src); ok {
			return Node{Type: "table", Attrs: map[string]any{"spec": spec}}
		}
	case "figure":
		if spec, ok := parseFigure(src); ok {
			return Node{Type: "figure", Attrs: map[string]any{"spec": spec}}
		}
	case "equation", "equation*", "align":
		return equationBlock(src)
	}
	if containerEnvs[env] {
		if n, ok := containerBlock(env, src); ok {
			return n
		}
	}
	return raw(envLabel(env))
}

func envLabel(env string) string {
	if l, ok := map[string]string{
		"itemize": "Lista", "enumerate": "Lista numerada", "table": "Tabela", "figure": "Figura",
		"abstract": "Resumo", "resumo": "Resumo", "quote": "Citação", "citacao": "Citação longa",
		"equation": "Equação", "align": "Equações", "align*": "Equações", "tabular": "Tabela",
		"longtable": "Tabela longa", "verbatim": "Texto literal", "lstlisting": "Código",
		"quotation": "Citação", "center": "Centralizado", "flushleft": "Alinhado à esquerda",
		"flushright": "Alinhado à direita", "otherlanguage": "Outro idioma", "otherlanguage*": "Outro idioma",
		"agradecimentos": "Agradecimentos", "dedicatoria": "Dedicatória", "epigrafe": "Epígrafe",
	}[env]; ok {
		return l
	}
	return "Bloco " + env
}

var (
	itemRe     = regexp.MustCompile(`^\s*\\item\b ?`)
	listOpenRe = regexp.MustCompile(`^\s*\\begin\{(itemize|enumerate)\}\s*$`)
	listEndRe  = regexp.MustCompile(`^\s*\\end\{(itemize|enumerate)\}\s*$`)
)

// listBlock: itens de texto, com sub-listas (S16). Item = parágrafo + sub-lista
// opcional. Qualquer outra coisa (\item[x], texto depois da sub-lista…) → bruto.
func listBlock(env, src string) (Node, bool) {
	lines := strings.Split(src, "\n")
	if strings.TrimSpace(lines[0]) != `\begin{`+env+`}` || strings.TrimSpace(lines[len(lines)-1]) != `\end{`+env+`}` {
		return Node{}, false
	}
	// agrupa linhas por item de nível 0
	var items [][]string
	depth := 0
	for _, l := range lines[1 : len(lines)-1] {
		if depth == 0 && itemRe.MatchString(l) {
			items = append(items, []string{itemRe.ReplaceAllString(l, "")})
			continue
		}
		if len(items) == 0 {
			if strings.TrimSpace(l) != "" {
				return Node{}, false
			}
			continue
		}
		if listOpenRe.MatchString(l) {
			depth++
		} else if listEndRe.MatchString(l) {
			depth--
		}
		items[len(items)-1] = append(items[len(items)-1], l)
	}
	if len(items) == 0 || depth != 0 {
		return Node{}, false
	}
	n := Node{Type: "list", Attrs: map[string]any{"kind": env}}
	for _, it := range items {
		item, ok := listItem(it)
		if !ok {
			return Node{}, false
		}
		n.Content = append(n.Content, item)
	}
	return n, true
}

// listItem: texto (várias linhas) + no máximo uma sub-lista no fim.
func listItem(lines []string) (Node, bool) {
	if strings.HasPrefix(lines[0], "[") {
		return Node{}, false
	}
	split := len(lines)
	for i, l := range lines {
		if listOpenRe.MatchString(l) {
			split = i
			break
		}
	}
	c, err := parseInline(strings.TrimSpace(strings.Join(lines[:split], "\n")), nil)
	if err != nil {
		return Node{}, false
	}
	item := Node{Type: "list_item", Content: []Node{{Type: "paragraph", Content: c}}}
	if split == len(lines) {
		return item, true
	}
	end := len(lines) - 1
	for end > split && strings.TrimSpace(lines[end]) == "" {
		end--
	}
	sub := lines[split : end+1]
	env := listOpenRe.FindStringSubmatch(sub[0])[1]
	nested, ok := listBlock(env, strings.Join(sub, "\n"))
	if !ok {
		return Node{}, false
	}
	item.Content = append(item.Content, nested)
	return item, true
}

// ambientes cujo conteúdo é texto comum (editável no visual)
var containerEnvs = map[string]bool{
	"resumo": true, "abstract": true, "quote": true, "quotation": true, "citacao": true,
	"center": true, "flushleft": true, "flushright": true, "otherlanguage": true, "otherlanguage*": true,
	"agradecimentos": true, "dedicatoria": true, "epigrafe": true,
}

// containerBlock: \begin{env}[…] / conteúdo / \end{env}, cada um em sua linha.
func containerBlock(env, src string) (Node, bool) {
	first := strings.IndexByte(src, '\n')
	last := strings.LastIndexByte(src, '\n')
	if first < 0 || last <= first {
		return Node{}, false
	}
	open, close := src[:first], src[last+1:]
	if strings.TrimSpace(close) != `\end{`+env+`}` {
		return Node{}, false
	}
	o := strings.TrimSpace(open)
	if e, ok := readArgs(o, len(`\begin{`+env+`}`)); !ok || e != len(o) {
		return Node{}, false
	}
	inner := (&parser{src: src[first+1 : last+1]}).run()
	return Node{Type: "container", Attrs: map[string]any{
		"env": env, "open": open, "close": close, "lead": inner.Attrs["lead"], "label": envLabel(env),
	}, Content: inner.Content}, true
}
