package latex

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// loadRe: o que o LaTeX carrega e pode estar na pasta do projeto.
	loadRe = regexp.MustCompile(`\\(documentclass|LoadClass|LoadClassWithOptions|usepackage|RequirePackage|RequirePackageWithOptions|input|include)\s*(?:\[[^\]]*\])?\s*\{([^}]*)\}`)
	// xeHint: fontes do sistema/arquivos .ttf (só XeLaTeX/LuaLaTeX).
	xeHint = regexp.MustCompile(`\\(?:setmainfont|setsansfont|setmonofont|newfontfamily|fontspec|RequireXeTeX)\b`)
	// luaHint: código Lua (só LuaLaTeX).
	luaHint = regexp.MustCompile(`\\(?:directlua|RequireLuaTeX)\b`)
)

// maxEngineFiles limita a varredura (projetos enormes, ciclos).
const maxEngineFiles = 80

// EngineIn escolhe o motor olhando o principal e também as classes, pacotes
// e arquivos \input que estão dentro do projeto: muitos modelos de
// universidade carregam fontspec dentro do próprio .cls (ex.: capa em Arial).
// O comentário "% !TEX program = …" no principal sempre vence.
func EngineIn(dir, mainFile string) string {
	src, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(mainFile)))
	if err != nil {
		return "pdflatex"
	}
	if m := magicProgramRe.FindStringSubmatch(string(src)); m != nil {
		switch e := strings.ToLower(m[1]); e {
		case "xelatex", "lualatex", "pdflatex":
			return e
		}
	}
	base := path.Dir(mainFile) // o LaTeX procura a partir da pasta do principal
	seen := map[string]bool{mainFile: true}
	queue := []string{mainFile}
	xe, lua := false, false
	for len(queue) > 0 && len(seen) <= maxEngineFiles {
		f := queue[0]
		queue = queue[1:]
		b := src
		if f != mainFile {
			if b, err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(f))); err != nil {
				continue
			}
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = StripComment(line)
			if !strings.Contains(line, `\`) {
				continue
			}
			lua = lua || luaHint.MatchString(line)
			xe = xe || xeHint.MatchString(line)
			for _, m := range loadRe.FindAllStringSubmatch(line, -1) {
				for _, name := range strings.Split(m[2], ",") {
					name = strings.TrimSpace(name)
					if name == "" {
						continue
					}
					var rel string
					switch m[1] {
					case "usepackage", "RequirePackage", "RequirePackageWithOptions":
						if name == "fontspec" || name == "unicode-math" {
							xe = true
						}
						if name == "luacode" || name == "luaotfload" {
							lua = true
						}
						rel = name + ".sty"
					case "documentclass", "LoadClass", "LoadClassWithOptions":
						rel = name + ".cls"
					default:
						rel = name
						if path.Ext(rel) == "" {
							rel += ".tex"
						}
					}
					p := path.Clean(path.Join(base, rel))
					if strings.HasPrefix(p, "../") || seen[p] {
						continue // fora do projeto: pacote do sistema
					}
					if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p))); err == nil {
						seen[p] = true
						queue = append(queue, p)
					}
				}
			}
		}
	}
	switch {
	case lua:
		return "lualatex"
	case xe:
		return "xelatex"
	}
	return "pdflatex"
}
