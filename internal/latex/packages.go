package latex

import (
	"regexp"
	"strings"
)

// PackageChoice é uma opção pronta (ex.: hyperref sem cor).
type PackageChoice struct {
	Label   string `json:"label"`
	Options string `json:"options"`
}

// PackageInfo descreve um pacote do catálogo (S11).
type PackageInfo struct {
	Name        string          `json:"name"`
	Category    string          `json:"category"`
	Description string          `json:"description"`
	Choices     []PackageChoice `json:"choices,omitempty"` // 1ª = padrão ao ativar
	Conflicts   []string        `json:"conflicts,omitempty"`
}

// Catalog devolve os pacotes curados, por categoria.
func Catalog() []PackageInfo {
	return []PackageInfo{
		{Name: "graphicx", Category: "Figuras", Description: "Inserir imagens (\\includegraphics)."},
		{Name: "subcaption", Category: "Figuras", Description: "Subfiguras (a), (b) lado a lado.", Conflicts: []string{"subfigure", "subfig"}},
		{Name: "float", Category: "Figuras", Description: "Permite fixar figura/tabela exatamente no lugar ([H])."},
		{Name: "caption", Category: "Figuras", Description: "Ajusta o estilo das legendas."},
		{Name: "booktabs", Category: "Tabelas", Description: "Linhas de tabela no padrão acadêmico (\\toprule, \\midrule)."},
		{Name: "tabularx", Category: "Tabelas", Description: "Tabelas com a largura da página."},
		{Name: "longtable", Category: "Tabelas", Description: "Tabelas que continuam em várias páginas."},
		{Name: "multirow", Category: "Tabelas", Description: "Células mescladas na vertical."},
		{Name: "amsmath", Category: "Matemática", Description: "Equações e alinhamentos (equation*, align)."},
		{Name: "amssymb", Category: "Matemática", Description: "Símbolos extras (ℝ, ℕ, ∄…)."},
		{Name: "siunitx", Category: "Matemática", Description: "Números e unidades no padrão SI (\\SI{10}{\\meter})."},
		{Name: "algorithm2e", Category: "Código e algoritmos", Description: "Algoritmos em pseudocódigo.", Choices: []PackageChoice{{"Com linhas e numeração", "ruled,linesnumbered"}, {"Simples", ""}}, Conflicts: []string{"algorithmic", "algpseudocode", "algorithm"}},
		{Name: "listings", Category: "Código e algoritmos", Description: "Código-fonte com destaque de sintaxe.", Conflicts: []string{"minted"}},
		{Name: "hyperref", Category: "Documento", Description: "Links clicáveis no PDF (sumário, citações, URLs).", Choices: []PackageChoice{{"Links sem cor (impressão)", "hidelinks"}, {"Links coloridos", "colorlinks"}}},
		{Name: "xcolor", Category: "Documento", Description: "Cores em textos e tabelas."},
		{Name: "geometry", Category: "Documento", Description: "Margens da página.", Choices: []PackageChoice{{"Margens ABNT (3/2 cm)", "top=3cm,left=3cm,bottom=2cm,right=2cm"}, {"Margens 2,5 cm", "margin=2.5cm"}}},
		{Name: "enumitem", Category: "Documento", Description: "Personaliza listas (espaçamento, numeração)."},
		{Name: "todonotes", Category: "Documento", Description: "Notas de revisão na margem (\\todo{…})."},
		{Name: "babel", Category: "Idioma e referências", Description: "Idioma do documento (hifenização, \"Figura\", \"Sumário\").", Choices: []PackageChoice{{"Português (Brasil)", "brazil"}, {"Inglês", "english"}, {"Inglês e português", "english,brazil"}}},
		{Name: "csquotes", Category: "Idioma e referências", Description: "Aspas corretas conforme o idioma (\\enquote{…})."},
		{Name: "glossaries", Category: "Idioma e referências", Description: "Glossário e lista de siglas."},
		{Name: "biblatex", Category: "Idioma e referências", Description: "Bibliografia moderna (requer biber).", Choices: []PackageChoice{{"ABNT", "style=abnt"}, {"Autor-ano", "style=authoryear"}, {"Numérico", "style=numeric"}}, Conflicts: []string{"natbib", "abntex2cite", "cite"}},
		{Name: "natbib", Category: "Idioma e referências", Description: "Citações autor-ano (\\citet, \\citep).", Conflicts: []string{"biblatex", "abntex2cite"}},
	}
}

// CatalogInfo busca um pacote do catálogo.
func CatalogInfo(name string) (PackageInfo, bool) {
	for _, p := range Catalog() {
		if p.Name == name {
			return p, true
		}
	}
	return PackageInfo{}, false
}

var usepkgLineRe = regexp.MustCompile(`\\usepackage\s*(?:\[([^\]]*)\])?\s*\{([^}]*)\}`)

// PackageOptions devolve as opções com que name é carregado ("" se sem opções) e se está carregado.
func PackageOptions(src, name string) (string, bool) {
	for _, line := range strings.Split(src, "\n") {
		for _, m := range usepkgLineRe.FindAllStringSubmatch(StripComment(line), -1) {
			for _, p := range strings.Split(m[2], ",") {
				if strings.TrimSpace(p) == name {
					return strings.TrimSpace(m[1]), true
				}
			}
		}
	}
	return "", false
}

// RemoveUsePackage remove name do preâmbulo: a linha inteira, ou só o nome
// quando está numa lista \usepackage{a,name,b}.
func RemoveUsePackage(src, name string) string {
	lines := strings.Split(src, "\n")
	out := lines[:0]
	for _, line := range lines {
		code := StripComment(line)
		m := usepkgLineRe.FindStringSubmatchIndex(code)
		if m == nil {
			out = append(out, line)
			continue
		}
		names := strings.Split(code[m[4]:m[5]], ",")
		var keep []string
		for _, p := range names {
			if strings.TrimSpace(p) != name {
				keep = append(keep, strings.TrimSpace(p))
			}
		}
		switch {
		case len(keep) == len(names):
			out = append(out, line)
		case len(keep) == 0 && strings.TrimSpace(code[:m[0]]+code[m[1]:]) == "":
			// linha só com esse \usepackage → remove
		default:
			out = append(out, line[:m[4]]+strings.Join(keep, ",")+line[m[5]:])
		}
	}
	return strings.Join(out, "\n")
}

// SetUsePackage garante \usepackage[opts]{name}: troca opções se já existe,
// senão insere antes de \begin{document}.
func SetUsePackage(src, name, opts string) string {
	line := `\usepackage{` + name + `}`
	if opts != "" {
		line = `\usepackage[` + opts + `]{` + name + `}`
	}
	if cur, ok := PackageOptions(src, name); ok {
		if cur == opts {
			return src
		}
		src = RemoveUsePackage(src, name)
	}
	idx := strings.Index(src, `\begin{document}`)
	if idx < 0 {
		return src
	}
	ls := strings.LastIndex(src[:idx], "\n") + 1
	return src[:ls] + line + "\n" + src[ls:]
}
