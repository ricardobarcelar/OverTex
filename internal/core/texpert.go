package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"runtime"
	"strings"

	"overtex/internal/latex"
	"overtex/internal/texdeps"
	"overtex/internal/texpert"
)

// Advise explica os problemas da última compilação, com correção quando possível (S12).
func (s *Service) Advise(project string, issues []latex.Issue) ([]texpert.Advice, error) {
	main, err := s.mainOf(project)
	if err != nil {
		return nil, err
	}
	cache := map[string][]string{}
	out := make([]texpert.Advice, 0, len(issues))
	var prev *latex.Issue
	for i, is := range issues {
		file := is.File
		if file == "" || !strings.HasSuffix(file, ".tex") {
			file = main
		}
		lines, ok := cache[file]
		if !ok {
			if src, err := s.ReadFile(project, file); err == nil {
				lines = strings.Split(src, "\n")
			}
			cache[file] = lines
		}
		if is.Line > len(lines) {
			is.Line = 0
		}
		a := texpert.AdviseIn(is, file, lines, prev)
		if m := undefRefRe.FindStringSubmatch(is.Message); m != nil {
			s.explainOrphanLabel(project, main, m[1], &a)
		}
		s.explainInstall(&a)
		out = append(out, a)
		prev = &issues[i]
	}
	return out, nil
}

var undefRefRe = regexp.MustCompile("^Reference [`']([^']+)' on page")

// explainOrphanLabel: o \label existe, mas num arquivo que não entra no
// documento (\input comentado ou ausente) — caso comum ao adaptar modelos.
func (s *Service) explainOrphanLabel(project, main, key string, a *texpert.Advice) {
	labels, err := s.Labels(project)
	if err != nil {
		return
	}
	var where []string
	for _, l := range labels {
		if l.Key == key {
			where = append(where, l.File)
		}
	}
	if len(where) == 0 {
		return
	}
	used := s.includedFiles(project, main)
	for _, f := range where {
		if used[f] {
			return // está no documento: basta compilar de novo
		}
	}
	a.Explanation = fmt.Sprintf(`O \label{%s} está em %s, mas esse arquivo não entra no documento (o \input dele está desligado com %% ou não existe). `+
		`Reative o \input desse arquivo ou apague esta referência.`, key, where[0])
}

// includedFiles: arquivos .tex alcançados a partir do principal por \input/\include.
func (s *Service) includedFiles(project, main string) map[string]bool {
	seen := map[string]bool{}
	base := path.Dir(main)
	if base == "." {
		base = ""
	}
	var walk func(f string)
	walk = func(f string) {
		if seen[f] {
			return
		}
		seen[f] = true
		src, err := s.ReadFile(project, f)
		if err != nil {
			return
		}
		for _, inc := range latex.Includes(src, base) {
			walk(inc.Target)
		}
	}
	walk(main)
	return seen
}

// Review revisa um arquivo .tex (aspas, %, reticências, \label…) (S12).
func (s *Service) Review(project, rel string) ([]texpert.Advice, error) {
	src, err := s.ReadFile(project, rel)
	if err != nil {
		return nil, err
	}
	out := texpert.Review(rel, src)
	if out == nil {
		out = []texpert.Advice{}
	}
	return out, nil
}

// ApplyFix aplica uma correção do TeXpert. Falha se o trecho mudou desde a sugestão.
func (s *Service) ApplyFix(project string, fix texpert.Fix) error {
	if fix.Install != nil {
		return s.InstallDep(fix.Install.File, fix.Install.Program)
	}
	if len(fix.Packages) > 0 {
		_, err := s.EnsurePackages(project, fix.Packages)
		return err
	}
	p, err := s.Resolve(project, fix.File)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	n := strings.Count(fix.Old, "\n") + 1
	i := fix.Line - 1
	if i < 0 || i+n > len(lines) || strings.Join(lines[i:i+n], "\n") != fix.Old {
		return errors.New("o trecho mudou desde a sugestão; compile ou revise de novo")
	}
	out := append(append(append([]string{}, lines[:i]...), strings.Split(fix.New, "\n")...), lines[i+n:]...)
	return s.WriteFile(project, fix.File, strings.Join(out, "\n"))
}

// Tip devolve uma dica curta para o texto antes do cursor (S12).
func (s *Service) Tip(prefix string) string { return texpert.Tip(prefix) }

// TipVisual é a dica para o editor visual; prefix é o LaTeX equivalente ao contexto do cursor (S16 CA4).
func (s *Service) TipVisual(prefix string) string { return texpert.TipFor(prefix, true) }

// FixAll aplica todas as correções da revisão do arquivo; devolve quantas.
func (s *Service) FixAll(project, rel string) (int, error) {
	n := 0
	for range 500 { // cada correção muda o arquivo: revisa de novo
		as, err := s.Review(project, rel)
		if err != nil {
			return n, err
		}
		var fix *texpert.Fix
		for _, a := range as {
			if a.Fix != nil {
				fix = a.Fix
				break
			}
		}
		if fix == nil {
			break
		}
		if err := s.ApplyFix(project, *fix); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// DocLanguage: idioma do documento p/ o corretor ortográfico (S18): "pt-BR" ou "en".
func (s *Service) DocLanguage(project string) string {
	src, err := s.readMain(project)
	if err != nil {
		return "pt-BR"
	}
	return latex.DocLanguage(src)
}

// explainInstall diz ao leigo o que o botão "Instalar" fará, conforme o
// LaTeX em uso; sem como instalar daqui, troca o botão pelo passo a passo (S31).
func (s *Service) explainInstall(a *texpert.Advice) {
	if a.Fix == nil || a.Fix.Install == nil {
		return
	}
	d := a.Fix.Install
	switch {
	case s.Tools.TinyTeX():
		a.Explanation += fmt.Sprintf(` Clique em "%s": o OverTex baixa da internet e compila de novo.`, a.Fix.Label)
	case s.Tools.CanApt() && d.Debian != "":
		a.Explanation += fmt.Sprintf(` Clique em "%s": o sistema vai pedir sua senha (a mesma de entrar no computador) `+
			`e instalar o pacote %s; depois o OverTex compila de novo.`, a.Fix.Label, d.Debian)
	case runtime.GOOS == "linux" && d.Debian != "":
		a.Explanation += " Para instalar, abra o Terminal e rode: sudo apt install " + d.Debian
		a.Fix = nil
	default:
		a.Explanation += " Instale o LaTeX do OverTex em Preferências → Ferramentas: ele baixa sozinho o que faltar."
		a.Fix = nil
	}
}

// InstallDep instala em segundo plano o arquivo ou programa que falta ao
// LaTeX (S31); acompanhar por ToolsStatus. O pacote vem só da tabela embutida.
func (s *Service) InstallDep(file, program string) error {
	d, ok := texdeps.File(file)
	if program != "" {
		d, ok = texdeps.Program(program)
	}
	if !ok {
		return fmt.Errorf("não sei qual pacote contém %s", file+program)
	}
	return s.Tools.Run("dep", func(ctx context.Context) error { return s.Tools.InstallDep(ctx, d) })
}
