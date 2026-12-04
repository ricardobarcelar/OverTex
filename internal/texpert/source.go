package texpert

import (
	"fmt"
	"regexp"
	"strings"

	"overtex/internal/latex"
)

var (
	clashRe  = regexp.MustCompile(`Option clash for package (\S+?)\.?$`)
	usePkgRe = regexp.MustCompile(`\\usepackage\s*(?:\[([^\]]*)\])?\s*\{([^}]*)\}`)
	unusedRe = regexp.MustCompile(`Unused global option\(s\):\s*\[([^\]]*)\]`)
	classRe  = regexp.MustCompile(`^(\s*\\documentclass\s*)\[([^\]]*)\]`)
)

// AdviseIn explica um problema usando o arquivo inteiro (lines) e o problema
// anterior (prev, pode ser nil). Casos que não precisam disso caem em Advise.
func AdviseIn(is latex.Issue, file string, lines []string, prev *latex.Issue) Advice {
	line := ""
	if is.Line > 0 && is.Line <= len(lines) {
		line = lines[is.Line-1]
	}
	msg := is.Message
	switch {
	case clashRe.MatchString(msg):
		return optionClash(is, file, lines, clashRe.FindStringSubmatch(msg)[1])
	case unusedRe.MatchString(msg):
		return unusedOptions(is, file, lines, unusedRe.FindStringSubmatch(msg)[1])
	case strings.Contains(msg, `Missing \begin{document}`):
		a := Advice{Severity: is.Severity, File: file, Line: is.Line, Title: `Falta \begin{document}`}
		switch {
		case prev != nil && prev.Severity == "error" && prev.File == is.File && abs(prev.Line-is.Line) <= 1:
			a.Title = "Consequência do erro anterior"
			a.Explanation = "Este erro é efeito do problema logo acima (mesma linha). Corrija aquele e compile de novo."
		case !hasBeginDocument(lines):
			a.Explanation = `Este arquivo não tem \begin{document}. Se ele é um capítulo, compile o arquivo principal (o que tem \documentclass).`
		default:
			a.Explanation = `Há texto ou comando de corpo no preâmbulo (antes de \begin{document}). No preâmbulo só vão configurações como \usepackage; mova o resto para depois de \begin{document}.`
		}
		return a
	}
	return Advise(is, file, line)
}

type pkgLoad struct {
	idx  int      // índice da linha
	opts []string // opções
	only bool     // a linha carrega só este pacote
}

// optionClash: pacote carregado com opções diferentes. Se a repetição está no
// próprio arquivo, comenta a carga repetida (juntando opções na primeira).
func optionClash(is latex.Issue, file string, lines []string, pkg string) Advice {
	a := Advice{Severity: is.Severity, File: file, Line: is.Line, Title: "Pacote " + pkg + " carregado com opções diferentes"}
	var loads []pkgLoad
	for i, l := range lines {
		for _, m := range usePkgRe.FindAllStringSubmatch(latex.StripComment(l), -1) {
			names := splitList(m[2])
			for _, n := range names {
				if n == pkg {
					loads = append(loads, pkgLoad{idx: i, opts: splitList(m[1]), only: len(names) == 1 && strings.Count(latex.StripComment(l), `\usepackage`) == 1})
				}
			}
		}
	}
	if len(loads) < 2 {
		a.Explanation = fmt.Sprintf(`O pacote %s já foi carregado antes (pela classe ou por outro pacote) com outras opções. Passe as opções em \documentclass[…] ou escreva \PassOptionsToPackage{opções}{%s} antes de \documentclass.`, pkg, pkg)
		return a
	}
	first, later := loads[0], loads[len(loads)-1]
	a.Line = later.idx + 1
	if pkg == "inputenc" {
		// O OverTex salva tudo em UTF-8: fica a carga com utf8, sai a outra.
		drop := later
		for _, l := range loads {
			if !(len(l.opts) == 1 && l.opts[0] == "utf8") {
				drop = l
			}
		}
		a.Title = "Pacote inputenc carregado duas vezes"
		a.Explanation = fmt.Sprintf("O arquivo define a codificação duas vezes (%s). O OverTex salva em UTF-8: basta manter utf8.", describeLoads(loads))
		a.Line = drop.idx + 1
		if drop.only {
			old := lines[drop.idx]
			a.Fix = &Fix{Label: "Remover a linha repetida", File: file, Line: drop.idx + 1, Old: old,
				New: "% " + strings.TrimRight(old, " \t") + "  % OverTex: inputenc repetido"}
		}
		return a
	}
	a.Title = "Pacote " + pkg + " carregado duas vezes"
	a.Explanation = fmt.Sprintf("O pacote %s aparece mais de uma vez com opções diferentes (%s). Junte as opções na primeira linha e remova a repetida.", pkg, describeLoads(loads))
	if !first.only || !later.only {
		return a
	}
	merged := append([]string{}, first.opts...)
	for _, o := range later.opts {
		if !contains(merged, o) {
			merged = append(merged, o)
		}
	}
	block := append([]string{}, lines[first.idx:later.idx+1]...)
	old := strings.Join(block, "\n")
	block[0] = usePkgRe.ReplaceAllLiteralString(block[0], fmt.Sprintf(`\usepackage[%s]{%s}`, strings.Join(merged, ","), pkg))
	last := len(block) - 1
	block[last] = "% " + strings.TrimRight(block[last], " \t") + "  % OverTex: opções movidas para a 1ª carga"
	a.Fix = &Fix{Label: "Juntar opções", File: file, Line: first.idx + 1, Old: old, New: strings.Join(block, "\n")}
	return a
}

func describeLoads(loads []pkgLoad) string {
	var parts []string
	for _, l := range loads {
		o := strings.Join(l.opts, ",")
		if o == "" {
			o = "sem opções"
		}
		parts = append(parts, fmt.Sprintf("%s na linha %d", o, l.idx+1))
	}
	return strings.Join(parts, "; ")
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func hasBeginDocument(lines []string) bool {
	for _, l := range lines {
		if strings.Contains(latex.StripComment(l), `\begin{document}`) {
			return true
		}
	}
	return false
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// unusedOptions: opções do \documentclass que nenhuma classe/pacote usou.
// Correção: tirá-las dos colchetes (o PDF não muda).
func unusedOptions(is latex.Issue, file string, lines []string, list string) Advice {
	var opts []string
	for _, o := range strings.Split(list, ",") {
		if o = strings.TrimSpace(o); o != "" {
			opts = append(opts, o)
		}
	}
	a := Advice{Severity: is.Severity, File: file, Title: "Opção sem efeito no \\documentclass: " + strings.Join(opts, ", ")}
	a.Explanation = "A classe do documento não reconhece esta opção, então ela é ignorada e o PDF sai igual. " +
		"Confira a grafia no manual do modelo; se não fizer falta, apague-a dos colchetes do \\documentclass."
	drop := map[string]bool{}
	for _, o := range opts {
		drop[o] = true
	}
	for i, line := range lines {
		m := classRe.FindStringSubmatchIndex(line)
		if m == nil {
			continue
		}
		a.Line = i + 1
		var keep []string
		for _, o := range strings.Split(line[m[4]:m[5]], ",") {
			if t := strings.TrimSpace(o); t != "" && !drop[t] {
				keep = append(keep, t)
			}
		}
		head := line[m[2]:m[3]]
		nl := head + line[m[1]:]
		if len(keep) > 0 {
			nl = head + "[" + strings.Join(keep, ", ") + "]" + line[m[1]:]
		}
		if nl != line {
			label := "Remover a opção"
			if len(opts) > 1 {
				label = "Remover as opções"
			}
			a.Fix = &Fix{Label: label, File: file, Line: i + 1, Old: line, New: nl}
		}
		break
	}
	return a
}
