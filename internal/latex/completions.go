package latex

import (
	"regexp"
	"strings"
)

// Completion é uma sugestão do autocompletar (S19). Snippet usa a sintaxe do
// CodeMirror: ${campo} marca onde o cursor para.
type Completion struct {
	Label   string `json:"label"`
	Detail  string `json:"detail,omitempty"`
	Snippet string `json:"snippet,omitempty"`
}

// CommonCommands: comandos mais usados em trabalhos acadêmicos.
var CommonCommands = []Completion{
	{"\\chapter", "capítulo", "\\chapter{${título}}"},
	{"\\section", "seção", "\\section{${título}}"},
	{"\\subsection", "subseção", "\\subsection{${título}}"},
	{"\\subsubsection", "subsubseção", "\\subsubsection{${título}}"},
	{"\\paragraph", "parágrafo com título", "\\paragraph{${título}}"},
	{"\\textbf", "negrito", "\\textbf{${texto}}"},
	{"\\textit", "itálico", "\\textit{${texto}}"},
	{"\\emph", "ênfase", "\\emph{${texto}}"},
	{"\\underline", "sublinhado", "\\underline{${texto}}"},
	{"\\texttt", "fonte de máquina", "\\texttt{${texto}}"},
	{"\\footnote", "nota de rodapé", "\\footnote{${texto}}"},
	{"\\label", "rótulo", "\\label{${chave}}"},
	{"\\ref", "referência a rótulo", "\\ref{${chave}}"},
	{"\\eqref", "referência a equação", "\\eqref{${chave}}"},
	{"\\autoref", "referência com nome", "\\autoref{${chave}}"},
	{"\\pageref", "página do rótulo", "\\pageref{${chave}}"},
	{"\\cite", "citação", "\\cite{${chave}}"},
	{"\\citeonline", "citação no texto (abnTeX2)", "\\citeonline{${chave}}"},
	{"\\textcite", "citação no texto (biblatex)", "\\textcite{${chave}}"},
	{"\\parencite", "citação entre parênteses", "\\parencite{${chave}}"},
	{"\\includegraphics", "imagem", "\\includegraphics[width=${0.8}\\linewidth]{${arquivo}}"},
	{"\\caption", "legenda", "\\caption{${legenda}}"},
	{"\\centering", "centralizar", ""},
	{"\\item", "item de lista", "\\item ${}"},
	{"\\url", "endereço web", "\\url{${endereço}}"},
	{"\\href", "link com texto", "\\href{${endereço}}{${texto}}"},
	{"\\frac", "fração", "\\frac{${a}}{${b}}"},
	{"\\sqrt", "raiz", "\\sqrt{${x}}"},
	{"\\sum", "somatório", "\\sum_{${i=1}}^{${n}}"},
	{"\\int", "integral", "\\int_{${a}}^{${b}}"},
	{"\\lim", "limite", "\\lim_{${x \\to \\infty}}"},
	{"\\mathbf", "negrito em fórmula", "\\mathbf{${x}}"},
	{"\\mathrm", "texto reto em fórmula", "\\mathrm{${x}}"},
	{"\\text", "texto em fórmula", "\\text{${texto}}"},
	{"\\left(", "parênteses ajustáveis", "\\left( ${} \\right)"},
	{"\\alpha", "α", ""}, {"\\beta", "β", ""}, {"\\gamma", "γ", ""}, {"\\delta", "δ", ""},
	{"\\epsilon", "ε", ""}, {"\\theta", "θ", ""}, {"\\lambda", "λ", ""}, {"\\mu", "μ", ""},
	{"\\pi", "π", ""}, {"\\sigma", "σ", ""}, {"\\omega", "ω", ""}, {"\\Delta", "Δ", ""},
	{"\\Sigma", "Σ", ""}, {"\\Omega", "Ω", ""},
	{"\\cdot", "·", ""}, {"\\times", "×", ""}, {"\\leq", "≤", ""}, {"\\geq", "≥", ""},
	{"\\neq", "≠", ""}, {"\\approx", "≈", ""}, {"\\infty", "∞", ""}, {"\\rightarrow", "→", ""},
	{"\\pm", "±", ""}, {"\\ldots", "…", ""},
	{"\\newpage", "nova página", ""}, {"\\clearpage", "nova página (despeja figuras)", ""},
	{"\\noindent", "sem recuo", ""}, {"\\vspace", "espaço vertical", "\\vspace{${1em}}"},
	{"\\hspace", "espaço horizontal", "\\hspace{${1em}}"},
	{"\\input", "incluir arquivo", "\\input{${arquivo}}"}, {"\\include", "incluir capítulo", "\\include{${arquivo}}"},
	{"\\tableofcontents", "sumário", ""}, {"\\listoffigures", "lista de figuras", ""},
	{"\\listoftables", "lista de tabelas", ""}, {"\\maketitle", "título", ""}, {"\\today", "data de hoje", ""},
	{"\\todo", "comentário de revisão", "\\todo{${comentário}}"},
	{"\\usepackage", "pacote", "\\usepackage{${pacote}}"},
}

// CommonEnvironments: ambientes mais usados.
var CommonEnvironments = []Completion{
	{"itemize", "lista", "\\item ${}"},
	{"enumerate", "lista numerada", "\\item ${}"},
	{"description", "lista de definições", "\\item[${termo}] ${}"},
	{"figure", "figura", "\\centering\n\\includegraphics[width=0.8\\linewidth]{${arquivo}}\n\\caption{${legenda}}\n\\label{fig:${chave}}"},
	{"table", "tabela", "\\centering\n\\caption{${legenda}}\n\\label{tab:${chave}}\n\\begin{tabular}{${ll}}\n${}\n\\end{tabular}"},
	{"tabular", "grade da tabela", "${}"},
	{"equation", "equação numerada", "${}"},
	{"equation*", "equação sem número", "${}"},
	{"align", "equações alinhadas", "${} &= ${} \\\\"},
	{"align*", "equações alinhadas sem número", "${} &= ${}"},
	{"quote", "citação curta destacada", "${}"},
	{"quotation", "citação longa", "${}"},
	{"citacao", "citação longa (abnTeX2)", "${}"},
	{"resumo", "resumo (abnTeX2)", "${}"},
	{"abstract", "abstract", "${}"},
	{"center", "centralizado", "${}"},
	{"minipage", "caixa", "${}"},
	{"verbatim", "texto literal", "${}"},
	{"lstlisting", "código-fonte", "${}"},
}

var (
	newCmdRe = regexp.MustCompile(`\\(?:re)?newcommand\*?\s*\{?\\([A-Za-z@]+)\}?\s*(?:\[(\d)\])?|\\DeclareMathOperator\*?\s*\{\\([A-Za-z]+)\}`)
	newEnvRe = regexp.MustCompile(`\\(?:re)?newenvironment\*?\s*\{([^}]+)\}`)
)

// DefinedCompletions acha \newcommand/\newenvironment no texto (comandos do projeto).
func DefinedCompletions(src string) (cmds, envs []Completion) {
	for _, line := range strings.Split(src, "\n") {
		line = StripComment(line)
		for _, m := range newCmdRe.FindAllStringSubmatch(line, -1) {
			name := m[1] + m[3]
			snip := ""
			if n := m[2]; n != "" && n != "0" {
				snip = `\` + name
				for i := 0; i < int(n[0]-'0'); i++ {
					snip += "{${}}"
				}
			}
			cmds = append(cmds, Completion{Label: `\` + name, Detail: "do projeto", Snippet: snip})
		}
		for _, m := range newEnvRe.FindAllStringSubmatch(line, -1) {
			envs = append(envs, Completion{Label: m[1], Detail: "do projeto", Snippet: "${}"})
		}
	}
	return cmds, envs
}

// MergeCompletions junta listas sem repetir rótulos (a 1ª vence) e ordena.
func MergeCompletions(lists ...[]Completion) []Completion {
	seen := map[string]bool{}
	var out []Completion
	for _, l := range lists {
		for _, c := range l {
			if !seen[c.Label] {
				seen[c.Label] = true
				out = append(out, c)
			}
		}
	}
	return out
}
