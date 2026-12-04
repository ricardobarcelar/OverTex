package texpert

import (
	"regexp"
	"strings"

	"overtex/internal/latex"
)

var (
	envRe      = regexp.MustCompile(`\\(begin|end)\{([^}]+)\}`)
	quoteRe    = regexp.MustCompile(`"([^"\s][^"]*)"`)
	oldFontRe  = regexp.MustCompile(`\{\\(bf|it|em|tt|sc)\s+([^{}]*)\}`)
	dollar2Re  = regexp.MustCompile(`\$\$(.+?)\$\$`)
	refSpaceRe = regexp.MustCompile(`([\p{L}\d.]) +\\(ref|eqref)\{`)
)

var oldFont = map[string]string{"bf": `\textbf`, "it": `\textit`, "em": `\emph`, "tt": `\texttt`, "sc": `\textsc`}

// ambientes cujo conteúdo não se revisa
var rawEnvs = map[string]bool{"verbatim": true, "lstlisting": true, "minted": true, "comment": true, "tikzpicture": true}

// ambientes matemáticos (… não vira \ldots, $$ etc.)
var mathEnvs = map[string]bool{
	"equation": true, "equation*": true, "align": true, "align*": true, "gather": true, "gather*": true,
	"multline": true, "multline*": true, "eqnarray": true, "eqnarray*": true, "displaymath": true, "math": true,
}

// Review revisa um arquivo .tex e devolve sugestões (cada uma com correção quando possível).
func Review(file, src string) []Advice {
	lines := strings.Split(src, "\n")
	var out []Advice
	var stack []string
	inDoc := !strings.Contains(src, `\begin{document}`) // arquivo de capítulo: tudo é corpo
	displayMath := false
	// figura/tabela aberta: profundidade na pilha e linhas (1-based) de \label/\caption
	floatDepth, floatLabel, floatCaption := 0, 0, 0

	add := func(i int, title, expl, label, newLine string) {
		a := Advice{Severity: "tip", Title: title, Explanation: expl, File: file, Line: i + 1}
		if newLine != "" && newLine != lines[i] {
			a.Fix = &Fix{Label: label, File: file, Line: i + 1, Old: lines[i], New: newLine}
		}
		out = append(out, a)
	}
	top := func() string {
		if len(stack) == 0 {
			return ""
		}
		return stack[len(stack)-1]
	}
	inMathEnv := func() bool {
		for _, e := range stack {
			if mathEnvs[e] {
				return true
			}
		}
		return false
	}

	for i, line := range lines {
		code := latex.StripComment(line)
		comment := line[len(code):]
		skip := rawEnvs[top()]
		if floatDepth > 0 {
			if floatCaption == 0 && strings.Contains(code, `\caption`) {
				floatCaption = i + 1
			}
			if floatLabel == 0 && strings.Contains(code, `\label`) {
				floatLabel = i + 1
			}
		}
		for _, m := range envRe.FindAllStringSubmatch(code, -1) {
			if m[1] == "begin" {
				if m[2] == "document" {
					inDoc = true
				}
				stack = append(stack, m[2])
				if m[2] == "figure" || m[2] == "table" {
					floatDepth, floatLabel, floatCaption = len(stack), 0, 0
				}
			} else if len(stack) > 0 {
				if len(stack) == floatDepth {
					if floatLabel > 0 && floatCaption > floatLabel {
						labelBeforeCaption(lines, floatLabel-1, floatCaption-1, file, &out)
					}
					floatDepth = 0
				}
				stack = stack[:len(stack)-1]
			}
		}
		if skip || !inDoc || strings.TrimSpace(code) == "" {
			continue
		}
		if strings.Contains(code, `\[`) {
			displayMath = true
		}
		mathNow := displayMath || inMathEnv()
		if strings.Contains(code, `\]`) {
			displayMath = false
		}

		// % depois de número: vira comentário e some do PDF
		if comment != "" {
			before := strings.TrimRight(code, " ")
			if before != "" && before[len(before)-1] >= '0' && before[len(before)-1] <= '9' {
				add(i, "% vira comentário",
					`Em LaTeX, % inicia um comentário: o resto da linha some do PDF. Para o símbolo de porcentagem, use \%.`,
					`Trocar % por \%`, code+`\`+comment)
				continue
			}
		}
		if mathNow {
			continue
		}
		mask := mathMask(code)
		outside := func(loc []int) bool { return !mask[loc[0]] }

		if loc := quoteRe.FindStringIndex(code); loc != nil && outside(loc) {
			nl := replaceOutside(code, mask, quoteRe, func(m []string) string { return "``" + m[1] + "''" })
			add(i, "Aspas retas", "Em LaTeX, aspas se escrevem ``assim'' (duas crases e dois apóstrofos); \" sai errado no PDF.",
				"Usar aspas do LaTeX", nl+comment)
		}
		if k := strings.Index(code, "..."); k >= 0 && !mask[k] && (k == 0 || code[k-1] != '\\') {
			add(i, "Reticências", `Use \ldots: os três pontos ficam com espaçamento correto.`,
				`Trocar ... por \ldots{}`, strings.ReplaceAll(code, "...", `\ldots{}`)+comment)
		}
		if loc := oldFontRe.FindStringIndex(code); loc != nil && outside(loc) {
			nl := oldFontRe.ReplaceAllStringFunc(code, func(s string) string {
				m := oldFontRe.FindStringSubmatch(s)
				return oldFont[m[1]] + "{" + m[2] + "}"
			})
			add(i, "Comando de fonte antigo", `{\bf …} e {\it …} são obsoletos; use \textbf{…} e \textit{…}.`, "Atualizar comando", nl+comment)
		}
		if dollar2Re.MatchString(code) {
			add(i, "Fórmula com $$", `$$ … $$ é do TeX antigo e atrapalha o espaçamento; use \[ … \] (ou o botão Equação).`,
				`Trocar $$ por \[ \]`, dollar2Re.ReplaceAllString(code, `\[$1\]`)+comment)
		}
		if loc := refSpaceRe.FindStringIndex(code); loc != nil && outside(loc) {
			add(i, "Espaço antes de \\ref", `Use ~ antes de \ref (ex.: Figura~\ref{…}) para o número não ficar sozinho no início da linha.`,
				"Usar espaço inseparável ~", refSpaceRe.ReplaceAllString(code, `$1~\$2{`)+comment)
		}
		// \\ no fim do parágrafo (linha seguinte em branco), fora de tabelas/listas
		if t := strings.TrimRight(code, " \t"); strings.HasSuffix(t, `\\`) && !strings.HasSuffix(t, `\\\\`) &&
			(len(stack) == 0 || top() == "document") &&
			i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" && strings.TrimSpace(strings.TrimSuffix(t, `\\`)) != "" {
			add(i, `\\ para mudar de parágrafo`, `Para novo parágrafo, deixe só uma linha em branco; \\ apenas quebra a linha e gera avisos.`,
				`Remover \\`, strings.TrimRight(strings.TrimSuffix(t, `\\`), " ")+comment)
		}
	}
	return out
}

// labelBeforeCaption: \label antes do \caption numera errado; propõe mover o \label.
func labelBeforeCaption(lines []string, l, c int, file string, out *[]Advice) {
	a := Advice{Severity: "tip", Title: `\label antes de \caption`, File: file, Line: l + 1,
		Explanation: `O \label precisa vir depois do \caption; senão a referência mostra o número errado.`}
	if strings.HasPrefix(strings.TrimSpace(lines[l]), `\label`) && strings.Count(lines[l], `\`) == 1 {
		moved := append(append([]string{}, lines[l+1:c+1]...), lines[l])
		a.Fix = &Fix{Label: `Mover \label para depois do \caption`, File: file, Line: l + 1,
			Old: strings.Join(lines[l:c+1], "\n"), New: strings.Join(moved, "\n")}
	}
	*out = append(*out, a)
}

// replaceOutside aplica re só nos trechos fora de fórmula.
func replaceOutside(code string, mask []bool, re *regexp.Regexp, f func([]string) string) string {
	var b strings.Builder
	last := 0
	for _, loc := range re.FindAllStringSubmatchIndex(code, -1) {
		if mask[loc[0]] {
			continue
		}
		b.WriteString(code[last:loc[0]])
		var groups []string
		for g := 0; g < len(loc); g += 2 {
			groups = append(groups, code[loc[g]:loc[g+1]])
		}
		b.WriteString(f(groups))
		last = loc[1]
	}
	b.WriteString(code[last:])
	return b.String()
}

// tips: dica por ambiente onde está o cursor.
var tips = map[string]string{
	"tabular":   `Tabela: edite pelo botão Tabela. Linhas no padrão acadêmico usam booktabs (\toprule, \midrule, \bottomrule) em vez de \hline.`,
	"tabularx":  `Tabela: edite pelo botão Tabela. Colunas X dividem a largura da página.`,
	"longtable": `Tabela longa: continua nas próximas páginas; repita o cabeçalho com \endhead.`,
	"table":     `Tabela: \caption vem antes do \label. Cite no texto com Tabela~\ref{…} (botão Referência).`,
	"figure":    `Figura: \caption vem antes do \label. Cite no texto com Figura~\ref{…} (botão Referência).`,
	"equation":  `Equação: dê um \label{eq:…} e cite com \eqref{…}. Para várias linhas, use o botão Equação (alinha em &=).`,
	"align":     `Várias linhas: & marca o ponto de alinhamento e \\ quebra a linha.`,
	"itemize":   `Lista: cada item começa com \item.`,
	"enumerate": `Lista numerada: cada item começa com \item.`,
	"resumo":    `Resumo: a NBR 6028 pede de 150 a 500 palavras em trabalhos acadêmicos, seguido das palavras-chave.`,
	"abstract":  `Abstract: tradução do resumo, de 150 a 500 palavras, seguida das keywords.`,
	"citacao":   `Citação longa (mais de 3 linhas): o abnTeX2 já recua e reduz a fonte, como pede a ABNT.`,
}

var citeOpenRe = regexp.MustCompile(`\\(?:cite\w*|textcite|parencite)\s*(?:\[[^\]]*\])*\{[^}]*$`)

// visualTips: no editor visual não se vê LaTeX; a dica fala dos cliques (S16 CA4).
var visualTips = map[string]string{
	"cite":      "Citação: passe o mouse para ver a chave; o botão Citar busca por autor, título ou ano.",
	"math":      "Fórmula: clique duas vezes para editar no assistente de equação (com pré-visualização).",
	"table":     "Tabela: clique para editar no assistente. Células aceitam fórmulas entre $ $ (ex.: $x^2$).",
	"figure":    "Figura: clique para trocar imagem, legenda e largura.",
	"equation":  "Equação: clique para editar. Cite no texto com o botão Referência.",
	"itemize":   "Lista: Enter cria item; Tab cria subitem; Shift+Tab volta um nível; Enter em item vazio sai da lista.",
	"enumerate": "Lista numerada: Enter cria item; Tab cria subitem; Shift+Tab volta um nível.",
}

// Tip devolve uma dica curta para o texto antes do cursor ("" se não houver).
func Tip(prefix string) string { return TipFor(prefix, false) }

// TipFor é Tip com textos próprios do editor visual (visual=true).
func TipFor(prefix string, visual bool) string {
	pick := func(key, code string) string {
		if t, ok := visualTips[key]; visual && ok {
			return t
		}
		return code
	}
	if citeOpenRe.MatchString(prefix) {
		return pick("cite", "Citação: use o botão Citar para buscar por autor, título, ano ou revista.")
	}
	if latex.InMath(prefix) {
		return pick("math", "Fórmula: use o botão Símbolos (Ω) para letras gregas e operadores; _ é índice e ^ é expoente.")
	}
	var stack []string
	for _, line := range strings.Split(prefix, "\n") {
		for _, m := range envRe.FindAllStringSubmatch(latex.StripComment(line), -1) {
			if m[1] == "begin" {
				stack = append(stack, strings.TrimSuffix(m[2], "*"))
			} else if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	for i := len(stack) - 1; i >= 0; i-- {
		if t, ok := tips[stack[i]]; ok {
			return pick(stack[i], t)
		}
	}
	return ""
}
