package latex

import (
	"regexp"
	"strings"
)

var mathEnvs = map[string]bool{
	"equation": true, "equation*": true, "align": true, "align*": true, "gather": true, "gather*": true,
	"multline": true, "multline*": true, "flalign": true, "flalign*": true, "eqnarray": true, "eqnarray*": true,
	"math": true, "displaymath": true, "alignat": true, "alignat*": true,
}

var envTokRe = regexp.MustCompile(`^\\(begin|end)\s*\{([^}]*)\}`)

// InMath diz se o fim de prefix (texto até o cursor) está em modo matemático.
// Considera $…$, $$…$$, \(…\), \[…\] e ambientes como equation/align.
func InMath(prefix string) bool {
	inline, display := false, false // $ e $$/\[ abertos
	parens := false                 // \( aberto
	envDepth := 0
	lines := strings.Split(prefix, "\n")
	for li, line := range lines {
		if li < len(lines)-1 || strings.Contains(line, "%") {
			line = StripComment(line)
		}
		for i := 0; i < len(line); i++ {
			c := line[i]
			switch {
			case c == '\\' && i+1 < len(line):
				n := line[i+1]
				switch n {
				case '(':
					parens = true
				case ')':
					parens = false
				case '[':
					display = true
				case ']':
					display = false
				case 'b', 'e':
					if m := envTokRe.FindStringSubmatch(line[i:]); m != nil {
						if mathEnvs[strings.TrimSpace(m[2])] {
							if m[1] == "begin" {
								envDepth++
							} else if envDepth > 0 {
								envDepth--
							}
						}
						i += len(m[0]) - 1
						continue
					}
				}
				i++ // pula caractere escapado (\$, \%, \\ …)
			case c == '$':
				if i+1 < len(line) && line[i+1] == '$' {
					display = !display
					i++
				} else {
					inline = !inline
				}
			}
		}
	}
	return inline || display || parens || envDepth > 0
}

// Symbol é um item da paleta (S07).
type Symbol struct {
	Char    string `json:"char"`    // como aparece no botão
	Latex   string `json:"latex"`   // comando inserido
	Name    string `json:"name"`    // dica pt-BR
	Package string `json:"package"` // pacote exigido ("" = nenhum)
}

// SymbolGroup agrupa símbolos.
type SymbolGroup struct {
	Name    string   `json:"name"`
	Symbols []Symbol `json:"symbols"`
}

func syms(pkg string, triples ...string) []Symbol {
	out := make([]Symbol, 0, len(triples)/3)
	for i := 0; i+2 < len(triples); i += 3 {
		out = append(out, Symbol{Char: triples[i], Latex: triples[i+1], Name: triples[i+2], Package: pkg})
	}
	return out
}

// Symbols devolve a paleta de símbolos.
func Symbols() []SymbolGroup {
	return []SymbolGroup{
		{"Letras gregas", syms("",
			"α", `\alpha`, "alfa", "β", `\beta`, "beta", "γ", `\gamma`, "gama", "δ", `\delta`, "delta",
			"ε", `\varepsilon`, "épsilon", "ζ", `\zeta`, "zeta", "η", `\eta`, "eta", "θ", `\theta`, "teta",
			"κ", `\kappa`, "capa", "λ", `\lambda`, "lambda", "μ", `\mu`, "mi", "ν", `\nu`, "ni",
			"ξ", `\xi`, "csi", "π", `\pi`, "pi", "ρ", `\rho`, "rô", "σ", `\sigma`, "sigma",
			"τ", `\tau`, "tau", "φ", `\varphi`, "fi", "χ", `\chi`, "qui", "ψ", `\psi`, "psi", "ω", `\omega`, "ômega",
			"Γ", `\Gamma`, "Gama", "Δ", `\Delta`, "Delta", "Θ", `\Theta`, "Teta", "Λ", `\Lambda`, "Lambda",
			"Π", `\Pi`, "Pi", "Σ", `\Sigma`, "Sigma", "Φ", `\Phi`, "Fi", "Ψ", `\Psi`, "Psi", "Ω", `\Omega`, "Ômega")},
		{"Operadores", syms("",
			"±", `\pm`, "mais ou menos", "∓", `\mp`, "menos ou mais", "×", `\times`, "vezes", "÷", `\div`, "dividido",
			"·", `\cdot`, "ponto", "∘", `\circ`, "composição", "∑", `\sum`, "somatório", "∏", `\prod`, "produtório",
			"∫", `\int`, "integral", "∬", `\iint`, "integral dupla", "∮", `\oint`, "integral de contorno",
			"√", `\sqrt{}`, "raiz", "∂", `\partial`, "derivada parcial", "∇", `\nabla`, "nabla", "∞", `\infty`, "infinito")},
		{"Relações", syms("",
			"≤", `\leq`, "menor ou igual", "≥", `\geq`, "maior ou igual", "≠", `\neq`, "diferente",
			"≈", `\approx`, "aproximadamente", "≡", `\equiv`, "equivalente", "∝", `\propto`, "proporcional",
			"∼", `\sim`, "similar", "≅", `\cong`, "congruente", "≪", `\ll`, "muito menor", "≫", `\gg`, "muito maior",
			"⊥", `\perp`, "perpendicular", "∥", `\parallel`, "paralelo")},
		{"Setas", syms("",
			"→", `\to`, "tende a / seta", "←", `\leftarrow`, "seta esquerda", "↔", `\leftrightarrow`, "seta dupla",
			"⇒", `\Rightarrow`, "implica", "⇐", `\Leftarrow`, "é implicado", "⇔", `\Leftrightarrow`, "se e somente se",
			"↦", `\mapsto`, "mapeia", "↑", `\uparrow`, "cima", "↓", `\downarrow`, "baixo")},
		{"Conjuntos e lógica", append(syms("",
			"∈", `\in`, "pertence", "∉", `\notin`, "não pertence", "⊂", `\subset`, "subconjunto",
			"⊆", `\subseteq`, "subconjunto ou igual", "∪", `\cup`, "união", "∩", `\cap`, "interseção",
			"∅", `\emptyset`, "vazio", "∀", `\forall`, "para todo", "∃", `\exists`, "existe",
			"¬", `\neg`, "não", "∧", `\land`, "e", "∨", `\lor`, "ou"),
			syms("amssymb",
				"ℝ", `\mathbb{R}`, "reais", "ℕ", `\mathbb{N}`, "naturais", "ℤ", `\mathbb{Z}`, "inteiros",
				"ℚ", `\mathbb{Q}`, "racionais", "ℂ", `\mathbb{C}`, "complexos", "∄", `\nexists`, "não existe")...)},
		{"Diversos", syms("",
			"…", `\ldots`, "reticências", "⋯", `\cdots`, "reticências centradas", "°", `^{\circ}`, "grau",
			"′", `'`, "linha (derivada)", "ℓ", `\ell`, "ele cursivo", "ħ", `\hbar`, "h cortado",
			"x̄", `\bar{x}`, "média (barra)", "x̂", `\hat{x}`, "chapéu", "x⃗", `\vec{x}`, "vetor", "ẋ", `\dot{x}`, "derivada temporal")},
	}
}
