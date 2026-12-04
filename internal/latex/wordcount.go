package latex

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// WordCount: contagem de palavras do documento (S20).
type WordCount struct {
	Total     int            `json:"total"`
	Parts     []WordPart     `json:"parts"`     // por capítulo (ou seção, sem capítulos)
	Abstracts []AbstractPart `json:"abstracts"` // resumo/abstract
	Figures   int            `json:"figures"`
	Tables    int            `json:"tables"`
	Equations int            `json:"equations"`
	Citations int            `json:"citations"` // chaves distintas citadas
}

// WordPart: palavras de um capítulo/seção.
type WordPart struct {
	Title string `json:"title"`
	Words int    `json:"words"`
	File  string `json:"file,omitempty"`
	Line  int    `json:"line,omitempty"`
}

// AbstractPart: resumo com aviso da NBR 6028 (150–500 palavras).
type AbstractPart struct {
	Title   string `json:"title"`
	Words   int    `json:"words"`
	Warning string `json:"warning,omitempty"`
}

var inputRe = regexp.MustCompile(`\\(input|include)\s*\{([^}]*)\}`)

// Flatten junta o documento a partir de mainFile, trocando \input/\include
// pelo conteúdo (sem comentários).
func Flatten(mainFile string, read Reader) string {
	base := path.Dir(mainFile)
	seen := map[string]bool{}
	var walk func(file string, depth int) string
	walk = func(file string, depth int) string {
		if depth > 16 || seen[file] {
			return ""
		}
		seen[file] = true
		src, err := read(file)
		if err != nil {
			return ""
		}
		lines := strings.Split(src, "\n")
		for i, l := range lines {
			lines[i] = StripComment(l)
		}
		return inputRe.ReplaceAllStringFunc(strings.Join(lines, "\n"), func(m string) string {
			arg := inputRe.FindStringSubmatch(m)[2]
			return "\n" + walk(resolveTex(base, arg), depth+1) + "\n"
		})
	}
	return walk(mainFile, 0)
}

var (
	beginDocRe = regexp.MustCompile(`\\begin\s*\{document\}`)
	endDocRe   = regexp.MustCompile(`\\end\s*\{document\}`)
	chapterRe  = regexp.MustCompile(`\\chapter\*?\s*(?:\[[^\]]*\])?\s*\{`)
	sectionRe  = regexp.MustCompile(`\\section\*?\s*(?:\[[^\]]*\])?\s*\{`)
	abstractRe = regexp.MustCompile(`\\begin\{(resumo|abstract)\}(\[[^\]]*\])?`)
	keywordsRe = regexp.MustCompile(`(?i)(palavras[- ]chave|key[- ]?words|palabras clave)`)
	figureRe   = regexp.MustCompile(`\\begin\{(?:figure|wrapfigure|sidewaysfigure)\*?\}`)
	tableRe    = regexp.MustCompile(`\\begin\{(?:table|longtable|sidewaystable)\*?\}`)
	equationRe = regexp.MustCompile(`\\begin\{(?:equation|align|gather|multline|eqnarray)\*?\}|(?:^|[^\\])\\\[`)
	citeKeysRe = regexp.MustCompile(`\\[A-Za-z]*cite[A-Za-z]*\*?\s*(?:\[[^\]]*\]\s*)*\{([^}]*)\}`)
)

// CountWords conta as palavras do texto corrido do documento já juntado
// (Flatten): só o corpo, sem comandos, fórmulas e comentários.
func CountWords(src string) WordCount {
	body := src
	if loc := beginDocRe.FindStringIndex(body); loc != nil {
		body = body[loc[1]:]
	}
	if loc := endDocRe.FindStringIndex(body); loc != nil {
		body = body[:loc[0]]
	}
	wc := WordCount{Parts: []WordPart{}, Abstracts: []AbstractPart{}}
	wc.Total = Words(body)

	heads := chapterRe.FindAllStringIndex(body, -1)
	if len(heads) == 0 {
		heads = sectionRe.FindAllStringIndex(body, -1)
	}
	if len(heads) > 0 {
		if n := Words(body[:heads[0][0]]); n > 0 {
			wc.Parts = append(wc.Parts, WordPart{Title: "Antes do 1º capítulo", Words: n})
		}
	}
	for i, hd := range heads {
		end := len(body)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		title, _ := braceArg(body, hd[1]-1)
		wc.Parts = append(wc.Parts, WordPart{Title: cleanTitle(title), Words: Words(body[hd[0]:end])})
	}

	for _, m := range abstractRe.FindAllStringSubmatchIndex(body, -1) {
		env := body[m[2]:m[3]]
		title := map[string]string{"resumo": "Resumo", "abstract": "Abstract"}[env]
		if m[4] >= 0 {
			title = strings.Trim(body[m[4]:m[5]], "[] ")
		}
		rest := body[m[1]:]
		if e := strings.Index(rest, `\end{`+env+`}`); e >= 0 {
			rest = rest[:e]
		}
		if k := keywordsRe.FindStringIndex(rest); k != nil {
			rest = rest[:k[0]] // palavras-chave não entram na contagem do resumo
		}
		n := Words(rest)
		a := AbstractPart{Title: title, Words: n}
		switch {
		case n < 150:
			a.Warning = fmt.Sprintf("%d palavras: abaixo de 150 (a NBR 6028 pede de 150 a 500)", n)
		case n > 500:
			a.Warning = fmt.Sprintf("%d palavras: acima de 500 (a NBR 6028 pede de 150 a 500)", n)
		}
		wc.Abstracts = append(wc.Abstracts, a)
	}

	wc.Figures = len(figureRe.FindAllStringIndex(body, -1))
	wc.Tables = len(tableRe.FindAllStringIndex(body, -1))
	wc.Equations = len(equationRe.FindAllStringIndex(body, -1))
	keys := map[string]bool{}
	for _, m := range citeKeysRe.FindAllStringSubmatch(body, -1) {
		for _, k := range strings.Split(m[1], ",") {
			if k = strings.TrimSpace(k); k != "" {
				keys[k] = true
			}
		}
	}
	wc.Citations = len(keys)
	return wc
}

// Words conta as palavras de um trecho LaTeX.
func Words(src string) int {
	n := 0
	for _, f := range strings.FieldsFunc(PlainText(src), func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '\'' || r == '’')
	}) {
		if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			n++
		}
	}
	return n
}

// Comandos cujos argumentos não são texto: quantos grupos {} pular.
var dropCmds = map[string]int{
	"label": 1, "ref": 1, "eqref": 1, "pageref": 1, "autoref": 1, "cref": 1, "Cref": 1, "vref": 1, "nameref": 1,
	"includegraphics": 1, "url": 1, "href": 1, "input": 1, "include": 1, "usepackage": 1,
	"bibliography": 1, "bibliographystyle": 1, "addbibresource": 1, "printbibliography": 0,
	"documentclass": 1, "vspace": 1, "hspace": 1, "setlength": 2, "addtolength": 2, "setcounter": 2,
	"addtocounter": 2, "newcommand": 2, "renewcommand": 2, "providecommand": 2, "newenvironment": 3,
	"renewenvironment": 3, "pagestyle": 1, "thispagestyle": 1, "pagenumbering": 1, "color": 1,
	"textcolor": 1, "selectlanguage": 1, "foreignlanguage": 1, "todo": 1, "graphicspath": 1,
	"addcontentsline": 3, "phantomsection": 0, "bibitem": 1, "hypersetup": 1, "definecolor": 3,
	"rule": 2, "fontsize": 2, "newpage": 0, "clearpage": 0, "cleardoublepage": 0,
}

// Ambientes pulados inteiros (fórmulas, código, desenhos).
var skipEnvs = map[string]bool{
	"equation": true, "equation*": true, "align": true, "align*": true, "gather": true, "gather*": true,
	"multline": true, "multline*": true, "eqnarray": true, "eqnarray*": true, "math": true, "displaymath": true,
	"verbatim": true, "verbatim*": true, "lstlisting": true, "minted": true, "tikzpicture": true,
	"tabular": true, "tabular*": true, "tabularx": true, "longtable": true, "comment": true,
}

// Flutuantes: só a legenda conta.
var floatEnvs = map[string]bool{
	"figure": true, "figure*": true, "table": true, "table*": true, "wrapfigure": true,
	"sidewaysfigure": true, "sidewaystable": true,
}

// Ambientes com argumento obrigatório que não é texto.
var envArgs = map[string]int{"otherlanguage": 1, "otherlanguage*": 1, "minipage": 1, "multicols": 1, "wrapfigure": 2}

// PlainText tira comandos, fórmulas e comentários, mantendo o texto.
func PlainText(s string) string {
	var b strings.Builder
	n := len(s)
	i := 0
	for i < n {
		c := s[i]
		switch {
		case c == '%':
			for i < n && s[i] != '\n' {
				i++
			}
		case c == '$':
			if strings.HasPrefix(s[i:], "$$") {
				i = skipPast(s, i+2, "$$")
			} else {
				i = skipDollar(s, i+1)
			}
			b.WriteByte(' ')
		case c == '{' || c == '}':
			i++
		case c == '~':
			b.WriteByte(' ')
			i++
		case c == '\\':
			i = command(s, i, &b)
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// command trata o comando em s[i] (uma '\') e devolve onde continuar.
func command(s string, i int, b *strings.Builder) int {
	n := len(s)
	j := i + 1
	if j >= n {
		return n
	}
	if !isLetter(s[j]) {
		switch s[j] {
		case '[':
			return skipPast(s, j+1, `\]`)
		case '(':
			return skipPast(s, j+1, `\)`)
		case '\\':
			b.WriteByte(' ')
			k := j + 1
			if k < n && s[k] == '*' {
				k++
			}
			return skipOpt(s, k)
		case '%', '&', '#', '_':
			b.WriteByte(s[j])
		default:
			b.WriteByte(' ')
		}
		return j + 1
	}
	for j < n && isLetter(s[j]) {
		j++
	}
	name := s[i+1 : j]
	b.WriteByte(' ')
	switch name {
	case "begin", "end":
		k := skipSpace(s, j)
		env, ok := braceArg(s, k)
		if !ok {
			return j
		}
		k += len(env) + 2
		if name == "end" {
			return k
		}
		if skipEnvs[env] || floatEnvs[env] {
			body, after := s[k:], n
			if e := strings.Index(body, `\end{`+env+`}`); e >= 0 {
				body, after = body[:e], k+e+len(`\end{`+env+`}`)
			}
			if floatEnvs[env] {
				for _, cap := range captions(body) {
					b.WriteString(PlainText(cap))
					b.WriteByte(' ')
				}
			}
			return after
		}
		k = skipOpt(s, k)
		for a := 0; a < envArgs[env]; a++ {
			k = skipGroup(s, skipSpace(s, k))
		}
		return k
	}
	k := j
	if k < n && s[k] == '*' {
		k++
	}
	if arity, drop := dropCmds[name]; drop {
		k = skipOpt(s, k)
		for a := 0; a < arity; a++ {
			k = skipOpt(s, skipSpace(s, k))
			k = skipGroup(s, skipSpace(s, k))
		}
		return k
	}
	if strings.Contains(name, "cite") {
		k = skipOpt(s, skipOpt(s, k))
		return skipGroup(s, skipSpace(s, k))
	}
	return skipOpt(s, k)
}

var captionRe = regexp.MustCompile(`\\caption\*?\s*(?:\[[^\]]*\])?\s*\{`)

func captions(s string) []string {
	var out []string
	for _, m := range captionRe.FindAllStringIndex(s, -1) {
		if c, ok := braceArg(s, m[1]-1); ok {
			out = append(out, c)
		}
	}
	return out
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '@' }

func skipSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

// skipOpt pula um [..] opcional (com chaves aninhadas).
func skipOpt(s string, i int) int {
	if i >= len(s) || s[i] != '[' {
		return i
	}
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case '{':
			depth++
		case '}':
			depth--
		case ']':
			if depth == 0 {
				return j + 1
			}
		}
	}
	return len(s)
}

func skipGroup(s string, i int) int {
	arg, ok := braceArg(s, i)
	if !ok {
		return i
	}
	return i + len(arg) + 2
}

func skipPast(s string, i int, end string) int {
	if e := strings.Index(s[i:], end); e >= 0 {
		return i + e + len(end)
	}
	return len(s)
}

func skipDollar(s string, i int) int {
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case '$':
			return j + 1
		}
	}
	return len(s)
}
