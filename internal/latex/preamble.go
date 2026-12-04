package latex

import (
	"regexp"
	"strings"
)

var usepackageRe = regexp.MustCompile(`\\usepackage\s*(?:\[[^\]]*\])?\s*\{([^}]*)\}`)

// LoadedPackages lista pacotes carregados por \usepackage (ignora comentários).
func LoadedPackages(src string) map[string]bool {
	got := map[string]bool{}
	for _, line := range strings.Split(src, "\n") {
		line = StripComment(line)
		for _, m := range usepackageRe.FindAllStringSubmatch(line, -1) {
			for _, p := range strings.Split(m[1], ",") {
				if p = strings.TrimSpace(p); p != "" {
					got[p] = true
				}
			}
		}
	}
	return got
}

// DocumentClass devolve a classe do documento (\documentclass[...]{x}).
func DocumentClass(src string) string {
	re := regexp.MustCompile(`\\documentclass\s*(?:\[[^\]]*\])?\s*\{([^}]*)\}`)
	for _, line := range strings.Split(src, "\n") {
		if m := re.FindStringSubmatch(StripComment(line)); m != nil {
			return strings.TrimSpace(m[1])
		}
	}
	// \documentclass com opções em várias linhas
	if m := re.FindStringSubmatch(src); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// EnsurePackages acrescenta \usepackage{p} antes de \begin{document} para
// cada pacote ausente. Devolve o novo texto e os pacotes adicionados.
func EnsurePackages(src string, pkgs []string) (string, []string) {
	loaded := LoadedPackages(src)
	var add []string
	for _, p := range pkgs {
		if !loaded[p] {
			add = append(add, p)
			loaded[p] = true
		}
	}
	if len(add) == 0 {
		return src, nil
	}
	idx := strings.Index(src, `\begin{document}`)
	if idx < 0 {
		return src, nil
	}
	var b strings.Builder
	b.WriteString("% Pacotes adicionados pelo OverTex\n")
	for _, p := range add {
		b.WriteString(`\usepackage{` + p + "}\n")
	}
	ins := b.String()
	// insere no início da linha do \begin{document}
	lineStart := strings.LastIndex(src[:idx], "\n") + 1
	return src[:lineStart] + ins + src[lineStart:], add
}

var babelPtRe = regexp.MustCompile(`(?i)(brazil|brazilian|portuguese|portugues|portuges)`)

// IsPortuguese diz se o documento é em português (abnTeX2 ou babel/polyglossia pt).
func IsPortuguese(src string) bool {
	if DocumentClass(src) == "abntex2" {
		return true
	}
	re := regexp.MustCompile(`\\(?:usepackage|documentclass)\s*\[([^\]]*)\]\s*\{(?:babel|abntex2|article|report|book)\}|\\setmainlanguage\{([^}]*)\}`)
	for _, line := range strings.Split(src, "\n") {
		for _, m := range re.FindAllStringSubmatch(StripComment(line), -1) {
			if babelPtRe.MatchString(m[1] + m[2]) {
				return true
			}
		}
	}
	return false
}

var englishRe = regexp.MustCompile(`(?i)\b(english|american|british|USenglish|UKenglish)\b`)

// DocLanguage: idioma do texto p/ o corretor (S18): "pt-BR" (padrão) ou "en".
// Português ganha se aparece; inglês só quando é o único idioma declarado.
func DocLanguage(src string) string {
	if IsPortuguese(src) {
		return "pt-BR"
	}
	re := regexp.MustCompile(`\\(?:usepackage|documentclass)\s*\[([^\]]*)\]\s*\{(?:babel|article|report|book|[a-z]+)\}|\\setmainlanguage\{([^}]*)\}`)
	for _, line := range strings.Split(src, "\n") {
		for _, m := range re.FindAllStringSubmatch(StripComment(line), -1) {
			if englishRe.MatchString(m[1] + " " + m[2]) {
				return "en"
			}
		}
	}
	return "pt-BR"
}
