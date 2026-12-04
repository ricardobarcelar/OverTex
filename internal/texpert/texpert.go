// Package texpert é o "especialista ao lado" (S12): explica erros do log,
// propõe correções de 1 clique, revisa o texto e dá dicas pelo contexto.
// Tudo local: nada sai da máquina.
package texpert

import (
	"fmt"
	"regexp"
	"strings"

	"overtex/internal/latex"
	"overtex/internal/texdeps"
)

// Fix é uma correção aplicável: troca as linhas Old (a partir de Line) por New
// no arquivo File, ou adiciona Packages ao preâmbulo.
type Fix struct {
	Label    string   `json:"label"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Old      string   `json:"old,omitempty"`
	New      string   `json:"new,omitempty"`
	Packages []string `json:"packages,omitempty"`
	// Install: instalar o que falta ao LaTeX (S31); o core completa a
	// explicação conforme o LaTeX em uso (TinyTeX, apt ou terminal).
	Install *texdeps.Dep `json:"install,omitempty"`
}

// Advice é uma explicação (com correção opcional).
type Advice struct {
	Severity    string `json:"severity"` // error | warning | tip
	Title       string `json:"title"`
	Explanation string `json:"explanation"`
	File        string `json:"file,omitempty"`
	Line        int    `json:"line,omitempty"`
	Fix         *Fix   `json:"fix,omitempty"`
}

var (
	envUndefRe = regexp.MustCompile(`Environment (\S+) undefined`)
	fileNotRe  = regexp.MustCompile("File [`']([^']+)' not found")
	unicodeRe  = regexp.MustCompile(`Unicode character (.+?) \(U\+([0-9A-Fa-f]+)\)`)
	citeRe     = regexp.MustCompile("Citation [`']([^']+)'")
	refRe      = regexp.MustCompile("Reference [`']([^']+)'")
	labelRe    = regexp.MustCompile("Label [`']([^']+)' multiply defined")
	cmdRe      = regexp.MustCompile(`\\([A-Za-z@]+)`)
	babelRe    = regexp.MustCompile(`Unknown option '([^']+)'.*definition file (\S+\.ldf) was not found`)
	progRe     = regexp.MustCompile(`^Program not found: (\S+)`)
	fontRe     = regexp.MustCompile(`The font "([^"]+)" cannot be found`)
)

// progUse: para que serve cada programa (explicação ao leigo).
var progUse = map[string]string{
	"biber": "gera a lista de referências (biblatex)", "bibtex": "gera a lista de referências",
	"xelatex": "compila documentos com fontes próprias (fontspec)", "lualatex": "compila documentos com fontes próprias",
	"pdflatex": "compila o documento", "makeglossaries": "gera o glossário e a lista de siglas",
	"makeindex": "gera o índice remissivo e listas", "xindy": "gera o índice remissivo",
}

// installFix: botão "Instalar …" (nil se a tabela não conhece).
func installFix(d texdeps.Dep, ok bool) *Fix {
	if !ok {
		return nil
	}
	return &Fix{Label: "Instalar " + d.Name, Install: &d}
}

// Advise explica um problema do log. line é o texto da linha indicada ("" se desconhecida).
func Advise(is latex.Issue, file, line string) Advice {
	a := Advice{Severity: is.Severity, File: file, Line: is.Line}
	lineFix := func(label, newLine string) *Fix {
		if is.Line <= 0 || newLine == line {
			return nil
		}
		return &Fix{Label: label, File: file, Line: is.Line, Old: line, New: newLine}
	}
	msg := is.Message
	switch {
	case strings.Contains(msg, "Undefined control sequence"):
		cmd := lastCmd(is.Context)
		if cmd == "" {
			cmd = guessUnknownCmd(line)
		}
		a.Title = "Comando desconhecido"
		a.Explanation = "O LaTeX não conhece este comando: pode ser erro de digitação ou falta o pacote que o define."
		if cmd == "" {
			break
		}
		a.Title = `Comando desconhecido: \` + cmd
		if pkg, ok := cmdPackages[cmd]; ok {
			a.Explanation = fmt.Sprintf(`\%s vem do pacote %s, que não está carregado no preâmbulo.`, cmd, pkg)
			a.Fix = &Fix{Label: "Adicionar pacote " + pkg, Packages: []string{pkg}}
		} else if s := closest(cmd); s != "" {
			a.Explanation = fmt.Sprintf(`Parece erro de digitação: você quis dizer \%s?`, s)
			a.Fix = lineFix(`Trocar por \`+s, replaceCmd(line, cmd, s))
		}
	case strings.Contains(msg, "Missing $ inserted"):
		a.Title = "Símbolo matemático fora de fórmula"
		a.Explanation = "Caracteres como _ e ^ e letras gregas só funcionam dentro de fórmula ($ … $). Em texto comum, o sublinhado se escreve \\_."
		if nl, label := fixMath(line); nl != "" {
			a.Fix = lineFix(label, nl)
		}
	case envUndefRe.MatchString(msg):
		env := envUndefRe.FindStringSubmatch(msg)[1]
		a.Title = "Ambiente desconhecido: " + env
		a.Explanation = fmt.Sprintf(`\begin{%s} não existe: verifique a grafia ou carregue o pacote que o define.`, env)
		if pkg, ok := envPackages[strings.TrimSuffix(env, "*")]; ok {
			a.Explanation = fmt.Sprintf(`O ambiente %s vem do pacote %s, que não está carregado.`, env, pkg)
			a.Fix = &Fix{Label: "Adicionar pacote " + pkg, Packages: []string{pkg}}
		}
	case fileNotRe.MatchString(msg):
		f := fileNotRe.FindStringSubmatch(msg)[1]
		a.Title = "Arquivo não encontrado: " + f
		d, known := texdeps.File(f)
		switch {
		case known:
			a.Title = "Falta instalar: " + d.Name
			a.Explanation = fmt.Sprintf("O documento usa %s, que vem do %s, ainda não instalado no seu LaTeX.", f, d.Name)
			a.Fix = installFix(d, true)
		case strings.HasSuffix(f, ".sty") || strings.HasSuffix(f, ".cls"):
			a.Explanation = "Este pacote/classe não faz parte do LaTeX padrão. Se veio com o modelo, o arquivo precisa estar na pasta do projeto (envie-o pela árvore de arquivos); confira também a grafia."
		case latexImage(f):
			a.Explanation = "A imagem não está na pasta do projeto. Envie-a pelo botão Figura e confira o nome (maiúsculas contam)."
		default:
			a.Explanation = "Confira o nome e a pasta do arquivo (maiúsculas contam; o caminho é relativo ao arquivo principal)."
		}
	case strings.Contains(msg, "Missing } inserted"), strings.Contains(msg, "File ended while scanning"),
		strings.Contains(msg, "Paragraph ended before"), strings.Contains(msg, "Runaway argument"):
		a.Title = "Chave { sem fechar"
		a.Explanation = "Toda chave { precisa de uma } correspondente. Confira o comando desta linha."
		if nl := closeBraces(line); nl != "" {
			a.Fix = lineFix("Fechar chave }", nl)
		}
	case strings.Contains(msg, "Extra }"):
		a.Title = "Chave } a mais"
		a.Explanation = "Há uma } sem a { correspondente. Remova-a ou abra a chave no lugar certo."
	case strings.Contains(msg, "Misplaced alignment tab"):
		a.Title = "Caractere & fora de tabela"
		a.Explanation = "& separa colunas de tabela. Para escrever o símbolo &, use \\&."
		a.Fix = lineFix(`Trocar & por \&`, escapeAmp(line))
	case strings.Contains(msg, "Extra alignment tab"):
		a.Title = "Linha da tabela com colunas demais"
		a.Explanation = "Esta linha tem mais & do que colunas definidas. Edite a tabela pelo botão Tabela para ajustar."
	case unicodeRe.MatchString(msg):
		m := unicodeRe.FindStringSubmatch(msg)
		a.Title = "Caractere especial: " + m[1]
		a.Explanation = "Este caractere (geralmente colado do Word/PDF) não é aceito pelo pdflatex."
		if rep, ok := unicodeMap[m[1]]; ok {
			a.Explanation += fmt.Sprintf(" Em LaTeX escreve-se %s.", rep)
			a.Fix = lineFix("Trocar por "+rep, strings.ReplaceAll(line, m[1], rep))
		}
	case strings.Contains(msg, "Lonely \\item"):
		a.Title = `\item fora de lista`
		a.Explanation = `Itens precisam estar entre \begin{itemize} e \end{itemize} (botão Lista).`
	case babelRe.MatchString(msg):
		m := babelRe.FindStringSubmatch(msg)
		d, ok := texdeps.File(m[2])
		name := "o idioma " + m[1]
		if ok {
			name = d.Name
		}
		a.Title = "Falta instalar: " + name
		a.Explanation = fmt.Sprintf("O documento (ou a classe do modelo) pede %s (%q nas opções do babel), que ainda não está instalado no seu LaTeX. "+
			"Se o texto não usa esse idioma, também dá para tirá-lo das opções.", name, m[1])
		a.Fix = installFix(d, ok)
	case progRe.MatchString(msg):
		p := progRe.FindStringSubmatch(msg)[1]
		d, ok := texdeps.Program(p)
		a.Title = "Falta instalar: programa " + p
		a.Explanation = fmt.Sprintf("O LaTeX precisa do programa %s, que não está instalado.", p)
		if use := progUse[p]; use != "" {
			a.Explanation = fmt.Sprintf("O LaTeX precisa do programa %s (ele %s), que não está instalado.", p, use)
		}
		a.Fix = installFix(d, ok)
	case fontRe.MatchString(msg):
		f := fontRe.FindStringSubmatch(msg)[1]
		a.Title = "Fonte não instalada: " + f
		a.Explanation = fmt.Sprintf("O modelo usa a fonte %q, que não está no computador. Instale-a (abra o arquivo .ttf/.otf e clique em Instalar; "+
			"fontes da Microsoft como Arial e Times New Roman: sudo apt install ttf-mscorefonts-installer) ou troque a fonte no preâmbulo (\\setmainfont).", f)
	case citeRe.MatchString(msg):
		k := citeRe.FindStringSubmatch(msg)[1]
		a.Title = "Citação sem referência: " + k
		a.Explanation = fmt.Sprintf("A chave %q não está no arquivo .bib. Use o botão Citar para escolher uma referência existente ou adicione-a na aba Referências.", k)
	case refRe.MatchString(msg):
		k := refRe.FindStringSubmatch(msg)[1]
		a.Title = "Referência a rótulo inexistente: " + k
		a.Explanation = fmt.Sprintf(`Não há \label{%s}. Use o botão Referência para escolher um rótulo existente; se acabou de criar, compile de novo.`, k)
	case labelRe.MatchString(msg):
		a.Title = "Rótulo repetido: " + labelRe.FindStringSubmatch(msg)[1]
		a.Explanation = "Dois \\label com o mesmo nome: as referências podem apontar para o lugar errado. Renomeie um deles."
	case strings.Contains(msg, "There were undefined references"), strings.Contains(msg, "Rerun to get"):
		a.Title = "Referências pendentes"
		a.Explanation = "Algumas referências só se resolvem compilando de novo. Se o aviso continuar, veja as citações/rótulos indicados."
	case strings.Contains(msg, "Overfull \\hbox"):
		a.Title = "Texto passou da margem"
		a.Explanation = "Uma palavra longa, URL ou fórmula não coube na linha. Reescreva a frase, use \\url{} para endereços ou reduza a tabela/figura."
	case strings.Contains(msg, "Underfull \\hbox"):
		a.Title = "Linha com espaçamento ruim"
		a.Explanation = "Geralmente causado por \\\\ para separar parágrafos. Para novo parágrafo, deixe uma linha em branco."
	case strings.Contains(msg, "Float too large"):
		a.Title = "Figura/tabela maior que a página"
		a.Explanation = "Reduza a largura/altura (ex.: width=0.8\\linewidth) ou divida a tabela (longtable)."
	case strings.Contains(msg, "Float(s) lost"), strings.Contains(msg, "Not in outer par mode"):
		a.Title = "Figura/tabela em lugar proibido"
		a.Explanation = "figure/table não podem ficar dentro de outra caixa, nota de rodapé ou minipage."
	case strings.Contains(msg, "pdftex not detected"):
		a.Title = "Aviso sem importância (XeLaTeX/LuaLaTeX)"
		a.Explanation = "Um pacote feito só para o pdfLaTeX (como o cmap, carregado pelo abnTeX2) percebeu que o documento usa XeLaTeX/LuaLaTeX e se desligou. " +
			"Nesses motores ele não faz falta: o PDF sai certo. Pode ignorar."
	default:
		a.Title = msg
		a.Explanation = is.Hint
		if a.Explanation == "" && is.Severity == "warning" {
			a.Explanation = "Aviso: normalmente não impede o PDF. Se o resultado estiver certo, pode ignorar."
		} else if a.Explanation == "" {
			a.Explanation = "O TeXpert ainda não conhece este problema. Veja a linha indicada."
		}
	}
	return a
}

func latexImage(f string) bool {
	f = strings.ToLower(f)
	for _, e := range []string{".png", ".jpg", ".jpeg", ".pdf", ".eps"} {
		if strings.HasSuffix(f, e) {
			return true
		}
	}
	return false
}

// lastCmd devolve o último comando (sem \) de um trecho do log.
func lastCmd(ctx string) string {
	m := cmdRe.FindAllStringSubmatch(ctx, -1)
	if len(m) == 0 {
		return ""
	}
	return m[len(m)-1][1]
}

// guessUnknownCmd procura na linha um comando de pacote conhecido ou com erro de digitação.
func guessUnknownCmd(line string) string {
	for _, m := range cmdRe.FindAllStringSubmatch(latex.StripComment(line), -1) {
		if _, ok := cmdPackages[m[1]]; ok {
			return m[1]
		}
		if closest(m[1]) != "" {
			return m[1]
		}
	}
	return ""
}

// replaceCmd troca a 1ª ocorrência de \old (palavra inteira) por \new.
func replaceCmd(line, old, new string) string {
	for i := 0; ; {
		j := strings.Index(line[i:], `\`+old)
		if j < 0 {
			return line
		}
		j += i
		end := j + 1 + len(old)
		if end == len(line) || !isLetter(line[end]) {
			return line[:j] + `\` + new + line[end:]
		}
		i = end
	}
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '@' }

// closest sugere o comando conhecido mais parecido (erro de digitação), ou "".
func closest(cmd string) string {
	limit := 1
	if len(cmd) >= 5 {
		limit = 2
	}
	best, bestD, tie := "", limit+1, false
	for _, k := range knownCmds {
		if k == cmd {
			return ""
		}
		d := levenshtein(cmd, k)
		switch {
		case d < bestD:
			best, bestD, tie = k, d, false
		case d == bestD:
			tie = true
		}
	}
	if tie || bestD > limit {
		return ""
	}
	return best
}

func levenshtein(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// mathMask marca os bytes da linha que estão dentro de $…$ ou \(…\).
func mathMask(s string) []bool {
	mask := make([]bool, len(s))
	in := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case '(':
				in = true
			case ')':
				in = false
			}
			mask[i], mask[i+1] = in, in
			i++
			continue
		}
		if s[i] == '$' {
			in = !in
			mask[i] = true
			continue
		}
		mask[i] = in
	}
	return mask
}

var (
	mathTokRe = regexp.MustCompile(`[A-Za-z0-9\\{}]*(?:[_^][A-Za-z0-9\\{}]+)+|\\(?:alpha|beta|gamma|delta|epsilon|varepsilon|theta|lambda|mu|pi|rho|sigma|tau|phi|omega|Delta|Gamma|Omega|Sigma|Phi|Pi|leq|geq|neq|times|cdot|infty|pm|approx|sum|int|frac|sqrt|partial|nabla|rightarrow|Rightarrow)(?:\{[^{}]*\})*`)
	identRe   = regexp.MustCompile(`^[A-Za-z0-9]{2,}(?:_[A-Za-z0-9]{2,})+$`)
)

// fixMath corrige o 1º trecho matemático fora de fórmula da linha.
func fixMath(line string) (string, string) {
	code := latex.StripComment(line)
	rest := line[len(code):]
	mask := mathMask(code)
	for _, m := range mathTokRe.FindAllStringIndex(code, -1) {
		if mask[m[0]] {
			continue
		}
		tok := code[m[0]:m[1]]
		if identRe.MatchString(tok) {
			return code[:m[0]] + strings.ReplaceAll(tok, "_", `\_`) + code[m[1]:] + rest, `Escrever o sublinhado como \_`
		}
		return code[:m[0]] + "$" + tok + "$" + code[m[1]:] + rest, "Colocar " + tok + " entre $ $"
	}
	return "", ""
}

// closeBraces acrescenta } que faltam no fim da linha (antes do comentário).
func closeBraces(line string) string {
	code := latex.StripComment(line)
	depth := 0
	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '\\':
			i++
		case '{':
			depth++
		case '}':
			depth--
		}
	}
	if depth <= 0 {
		return ""
	}
	trimmed := strings.TrimRight(code, " \t")
	return trimmed + strings.Repeat("}", depth) + code[len(trimmed):] + line[len(code):]
}

// escapeAmp troca & sem escape (fora do comentário) por \&.
func escapeAmp(line string) string {
	code := latex.StripComment(line)
	var b strings.Builder
	for i := 0; i < len(code); i++ {
		if code[i] == '\\' && i+1 < len(code) {
			b.WriteString(code[i : i+2])
			i++
			continue
		}
		if code[i] == '&' {
			b.WriteString(`\&`)
			continue
		}
		b.WriteByte(code[i])
	}
	return b.String() + line[len(code):]
}
