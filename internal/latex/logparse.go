package latex

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Issue é um erro ou aviso extraído do log.
type Issue struct {
	Severity string `json:"severity"` // error | warning
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
	Hint     string `json:"hint"`              // explicação em pt-BR
	Context  string `json:"context,omitempty"` // trecho "l.N …" do log (até o ponto do erro)
}

var (
	fileLineRe   = regexp.MustCompile(`^(\.?/?[^\s:][^:]*\.(?:tex|sty|cls|bib|bbl)):(\d+): (.+)$`)
	bangRe       = regexp.MustCompile(`^! (.+)$`)
	warnRe       = regexp.MustCompile(`^(?:LaTeX|Package (\S+)|Class (\S+)) Warning: (.+)$`)
	pkgErrRe     = regexp.MustCompile(`^(?:Package|Class) (\S+) Error: `)
	inputLineRe  = regexp.MustCompile(`on input line (\d+)`)
	lineNumberRe = regexp.MustCompile(`^l\.(\d+) ?(.*)$`)
)

// hints traduz mensagens comuns (substring → explicação).
var hints = []struct{ key, hint string }{
	{"Undefined control sequence", "Comando desconhecido: verifique a grafia do comando ou se o pacote que o define foi carregado."},
	{"Missing $ inserted", "Símbolo matemático fora do modo matemático: coloque a fórmula entre $ … $ ou use o botão Equação."},
	{"not found", "Arquivo não encontrado: confira o nome e a pasta do arquivo (ou instale o pacote)."},
	{"Missing } inserted", "Falta fechar uma chave }: confira se cada { tem seu }."},
	{"Extra }", "Há uma chave } a mais: remova-a ou abra a { correspondente."},
	{"Extra alignment tab", "Uma linha da tabela tem mais colunas (&) do que o definido: use o assistente de Tabela."},
	{"Misplaced alignment tab", "Caractere & fora de tabela: para escrever o símbolo, use \\&."},
	{"Environment", "Ambiente não definido: verifique \\begin{…}/\\end{…} ou carregue o pacote do ambiente."},
	{"\\begin{document} ended by", "Um \\begin{…} não foi fechado com \\end{…} correspondente."},
	{"Citation", "Citação sem referência: confira a chave no arquivo .bib e compile novamente."},
	{"Reference", "Referência cruzada sem rótulo: confira o \\label correspondente; pode precisar compilar de novo."},
	{"There were undefined references", "Há referências indefinidas: confira rótulos e citações."},
	{"File ended while scanning", "O arquivo terminou com um comando aberto: provavelmente falta fechar uma chave }."},
	{"Paragraph ended before", "Parágrafo terminou dentro de um comando: provavelmente falta fechar uma chave }."},
	{"Overfull \\hbox", "Texto ultrapassou a margem: reescreva a frase ou permita hifenização."},
}

// HintFor devolve explicação pt-BR para uma mensagem, ou "".
func HintFor(msg string) string {
	for _, h := range hints {
		if strings.Contains(msg, h.key) {
			return h.hint
		}
	}
	return ""
}

// ParseLog extrai erros e avisos de um log gerado com -file-line-error.
func ParseLog(log string) []Issue {
	var out []Issue
	lines := strings.Split(log, "\n")
	fileAt := fileStack(lines)
	seen := map[string]bool{}
	add := func(is Issue) {
		key := is.Severity + is.File + strconv.Itoa(is.Line) + is.Message
		if seen[key] {
			return
		}
		seen[key] = true
		is.Hint = HintFor(is.Message)
		out = append(out, is)
	}
	for i := 0; i < len(lines); i++ {
		l := strings.TrimRight(lines[i], "\r")
		if m := fileLineRe.FindStringSubmatch(l); m != nil {
			l, i = joinWrapped(lines, i)
			m = fileLineRe.FindStringSubmatch(l)
			n, _ := strconv.Atoi(m[2])
			msg := strings.TrimSpace(m[3])
			// erro de pacote continua em linhas "(pacote)   texto"
			if pm := pkgErrRe.FindStringSubmatch(msg); pm != nil {
				prefix := "(" + pm[1] + ")"
				for i+1 < len(lines) && strings.HasPrefix(lines[i+1], prefix) {
					var more string
					more, i = joinWrapped(lines, i+1)
					msg += " " + strings.TrimSpace(strings.TrimPrefix(more, prefix))
				}
			}
			is := Issue{Severity: "error", File: cleanPath(m[1]), Line: n, Message: msg}
			for j := i + 1; j < len(lines) && j < i+12; j++ {
				if lm := lineNumberRe.FindStringSubmatch(strings.TrimRight(lines[j], "\r")); lm != nil {
					is.Context = lm[2]
					break
				}
			}
			add(is)
			continue
		}
		if m := bangRe.FindStringSubmatch(l); m != nil {
			is := Issue{Severity: "error", Message: strings.TrimSpace(m[1])}
			for j := i + 1; j < len(lines) && j < i+12; j++ {
				if lm := lineNumberRe.FindStringSubmatch(strings.TrimRight(lines[j], "\r")); lm != nil {
					is.Line, _ = strconv.Atoi(lm[1])
					is.Context = lm[2]
					break
				}
			}
			add(is)
			continue
		}
		if m := warnRe.FindStringSubmatch(l); m != nil {
			at := fileAt[i]
			l, i = joinWrapped(lines, i)
			m = warnRe.FindStringSubmatch(l)
			msg := m[3]
			// avisos de pacote continuam em linhas "(pacote)   texto"
			if pkg := m[1] + m[2]; pkg != "" {
				prefix := "(" + pkg + ")"
				for i+1 < len(lines) && strings.HasPrefix(lines[i+1], prefix) {
					var more string
					more, i = joinWrapped(lines, i+1)
					msg += " " + strings.TrimSpace(strings.TrimPrefix(more, prefix))
				}
			} else if !strings.HasSuffix(msg, ".") && i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
				i++ // continuação (ex.: "Unused global option(s):" ↵ "    [x].")
				msg += " " + strings.TrimSpace(lines[i])
			}
			is := Issue{Severity: "warning", Message: strings.TrimSpace(msg)}
			if lm := inputLineRe.FindStringSubmatch(msg); lm != nil {
				is.Line, _ = strconv.Atoi(lm[1])
				is.File = at
			}
			add(is)
		}
	}
	return out
}

var openFileRe = regexp.MustCompile(`^\.{0,2}/?[^\s()]*\.[A-Za-z0-9]+$`)

// fileStack segue os "(arquivo" e ")" do log e devolve, para cada linha, o
// .tex do projeto que estava sendo lido no início dela ("" se for arquivo do
// sistema ou desconhecido). Serve para saber de onde vem "on input line N".
func fileStack(lines []string) []string {
	at := make([]string, len(lines))
	var stack []string
	top := func() string {
		if len(stack) == 0 {
			return ""
		}
		f := stack[len(stack)-1]
		if strings.HasSuffix(f, ".tex") && !strings.HasPrefix(f, "/") {
			return cleanPath(f)
		}
		return ""
	}
	for i := 0; i < len(lines); {
		start := i
		l, end := joinWrapped(lines, i)
		for k := start; k <= end; k++ {
			at[k] = top()
		}
		if strings.HasPrefix(l, "Overfull \\hbox") || strings.HasPrefix(l, "Underfull \\hbox") {
			// depois vem o texto da linha diagramada (ex.: "([][]DEPOI-"), cujos
			// parênteses não são arquivos: pula até a linha em branco
			for end++; end < len(lines) && strings.TrimSpace(lines[end]) != ""; end++ {
				at[end] = top()
			}
			i = end
			continue
		}
		for j := 0; j < len(l); j++ {
			switch l[j] {
			case '(':
				k := j + 1
				for k < len(l) && !strings.ContainsRune(" \t()", rune(l[k])) {
					k++
				}
				tok := ""
				if openFileRe.MatchString(l[j+1 : k]) {
					tok = l[j+1 : k]
				}
				stack = append(stack, tok)
			case ')':
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			}
		}
		i = end + 1
	}
	return at
}

// logWidth: o TeX quebra as linhas do log em 79 colunas (max_print_line).
const logWidth = 79

// joinWrapped junta a linha i com as seguintes enquanto ela tiver exatamente
// logWidth colunas (quebra do TeX, não do autor). Devolve o texto e o índice
// da última linha usada.
func joinWrapped(lines []string, i int) (string, int) {
	cur := strings.TrimRight(lines[i], "\r")
	l := cur
	for wrapped(cur) && i+1 < len(lines) {
		next := strings.TrimRight(lines[i+1], "\r")
		if next == "" {
			break
		}
		i++
		cur = next
		l += cur
	}
	return l, i
}

// wrapped: pdfTeX conta bytes; XeTeX/LuaTeX contam caracteres.
func wrapped(l string) bool {
	return len(l) == logWidth || utf8.RuneCountInString(l) == logWidth
}

func cleanPath(p string) string {
	return strings.TrimPrefix(p, "./")
}

// missingProgRe: programa que o latexmk tentou rodar e não existe
// (Linux/macOS: "sh: 1: biber: not found"; Windows: "'biber' is not recognized";
// regra do OverTex, S32: `Can't exec "makeglossaries"`).
var missingProgRe = regexp.MustCompile(`(?m)(?:^sh: (?:\d+: )?([\w.-]+): (?:command )?not found|^'([\w.-]+)' is not recognized as an internal or external command|^Can't exec "([\w.-]+)")`)

// MissingPrograms lê a saída do latexmk e devolve um erro por programa faltando.
func MissingPrograms(out string) []Issue {
	var is []Issue
	seen := map[string]bool{}
	for _, m := range missingProgRe.FindAllStringSubmatch(out, -1) {
		p := strings.TrimSuffix(m[1]+m[2]+m[3], ".exe")
		if !seen[p] {
			seen[p] = true
			is = append(is, Issue{Severity: "error", Message: "Program not found: " + p})
		}
	}
	return is
}
