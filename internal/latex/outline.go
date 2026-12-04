// Package latex contém a "inteligência" LaTeX do OverTex: sumário,
// compilação, leitura de log e ajustes de preâmbulo.
package latex

import (
	"path"
	"regexp"
	"strings"
)

// Section é um item do sumário.
type Section struct {
	Level int    `json:"level"` // 0=part 1=chapter 2=section 3=subsection 4=subsubsection
	Kind  string `json:"kind"`
	Title string `json:"title"`
	File  string `json:"file"` // caminho relativo ao projeto
	Line  int    `json:"line"` // 1-based
}

var levels = map[string]int{
	"part": 0, "chapter": 1, "section": 2, "subsection": 3, "subsubsection": 4,
}

// \section*[curto]{Título}  |  \input{arquivo}  |  \include{arquivo}
var cmdRe = regexp.MustCompile(`\\(part|chapter|section|subsection|subsubsection|input|include)\b\*?\s*(?:\[[^\]]*\])?\s*\{`)

// Reader lê um arquivo do projeto pelo caminho relativo.
type Reader func(rel string) (string, error)

// Outline monta o sumário a partir de mainFile seguindo \input e \include.
func Outline(mainFile string, read Reader) []Section {
	var out []Section
	seen := map[string]bool{}
	base := path.Dir(mainFile) // LaTeX resolve \input relativo à pasta do principal
	var walk func(file string, depth int)
	walk = func(file string, depth int) {
		if depth > 16 || seen[file] {
			return
		}
		seen[file] = true
		src, err := read(file)
		if err != nil {
			return
		}
		for i, raw := range strings.Split(src, "\n") {
			line := StripComment(raw)
			for _, m := range cmdRe.FindAllStringSubmatchIndex(line, -1) {
				name := line[m[2]:m[3]]
				arg, ok := braceArg(line, m[1]-1)
				if !ok {
					continue
				}
				if name == "input" || name == "include" {
					walk(resolveTex(base, arg), depth+1)
					continue
				}
				out = append(out, Section{
					Level: levels[name],
					Kind:  name,
					Title: cleanTitle(arg),
					File:  file,
					Line:  i + 1,
				})
			}
		}
	}
	walk(mainFile, 0)
	return out
}

// StripComment remove o comentário (%) de uma linha, respeitando \%.
func StripComment(line string) string {
	for i := 0; i < len(line); i++ {
		if line[i] == '%' {
			bs := 0
			for j := i - 1; j >= 0 && line[j] == '\\'; j-- {
				bs++
			}
			if bs%2 == 0 {
				return line[:i]
			}
		}
	}
	return line
}

// braceArg lê o conteúdo de {...} balanceado começando em open (índice do '{').
func braceArg(s string, open int) (string, bool) {
	if open >= len(s) || s[open] != '{' {
		return "", false
	}
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[open+1 : i], true
			}
		}
	}
	return "", false
}

// resolveTex resolve \input relativo à pasta do arquivo principal.
func resolveTex(base, arg string) string {
	arg = strings.TrimSpace(arg)
	if path.Ext(arg) == "" {
		arg += ".tex"
	}
	return path.Clean(path.Join(base, arg))
}

var simpleCmdRe = regexp.MustCompile(`\\(?:textbf|textit|emph|texttt|underline)\{([^{}]*)\}`)

func cleanTitle(t string) string {
	t = simpleCmdRe.ReplaceAllString(t, "$1")
	t = strings.ReplaceAll(t, `\\`, " ")
	return strings.Join(strings.Fields(t), " ")
}

// Include: linha com \input/\include e o arquivo que ela inclui.
type Include struct {
	Line   int    // 1-based
	Target string // caminho relativo ao projeto
}

// Includes lista os \input/\include de src (base: pasta do principal).
func Includes(src, base string) []Include {
	var out []Include
	for i, raw := range strings.Split(src, "\n") {
		line := StripComment(raw)
		for _, m := range cmdRe.FindAllStringSubmatchIndex(line, -1) {
			name := line[m[2]:m[3]]
			if name != "input" && name != "include" {
				continue
			}
			if arg, ok := braceArg(line, m[1]-1); ok {
				out = append(out, Include{Line: i + 1, Target: resolveTex(base, arg)})
			}
		}
	}
	return out
}
