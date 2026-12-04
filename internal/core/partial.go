package core

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"overtex/internal/latex"
)

// PartialFile: cópia temporária do principal usada no "Só este capítulo" (S26).
const PartialFile = ".overtex-parcial.tex"

// partialSource monta o principal com só o \input/\include que leva a file
// (os outros do corpo ficam comentados, mesmas linhas).
func (s *Service) partialSource(project, mainFile, file string) (string, error) {
	src, err := s.ReadFile(project, mainFile)
	if err != nil {
		return "", err
	}
	base := path.Dir(mainFile)
	// arquivos alcançados a partir de cada \input do principal
	reaches := func(start string) bool {
		seen := map[string]bool{}
		var walk func(f string, depth int) bool
		walk = func(f string, depth int) bool {
			if f == file {
				return true
			}
			if depth > 16 || seen[f] {
				return false
			}
			seen[f] = true
			txt, err := s.ReadFile(project, f)
			if err != nil {
				return false
			}
			for _, inc := range latex.Includes(txt, base) {
				if walk(inc.Target, depth+1) {
					return true
				}
			}
			return false
		}
		return walk(start, 0)
	}
	lines := strings.Split(src, "\n")
	body := -1
	for i, l := range lines {
		if strings.Contains(latex.StripComment(l), `\begin{document}`) {
			body = i
			break
		}
	}
	found := false
	for _, inc := range latex.Includes(src, base) {
		if inc.Line-1 <= body {
			continue // preâmbulo fica igual
		}
		if !found && reaches(inc.Target) {
			found = true
			continue
		}
		lines[inc.Line-1] = "% " + lines[inc.Line-1] + "  % OverTex: só um capítulo"
	}
	if !found {
		return "", errors.New("este arquivo não é um capítulo incluído pelo principal: compilando tudo")
	}
	return strings.Join(lines, "\n"), nil
}

// CompilePartial compila o documento só com o capítulo file (S26).
func (s *Service) CompilePartial(project, file string) (latex.Result, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return latex.Result{}, err
	}
	mainFile, err := s.mainOf(project)
	if err != nil {
		return latex.Result{}, err
	}
	src, err := s.partialSource(project, mainFile, file)
	if err != nil {
		return latex.Result{}, err
	}
	_, _ = s.SyncBib(project)
	tmp := filepath.Join(dir, filepath.FromSlash(path.Dir(mainFile)), PartialFile)
	if err := os.WriteFile(tmp, []byte(src), 0o644); err != nil {
		return latex.Result{}, err
	}
	defer os.Remove(tmp)
	s.partialMu.Lock()
	s.partialBuilt[project] = true
	s.partialMu.Unlock()
	r := s.compiler.CompileWith(context.Background(), dir, mainFile, latex.Options{Source: PartialFile, Force: true})
	r.Partial = file
	if r.Issues == nil {
		r.Issues = []latex.Issue{}
	}
	return r, nil
}

// needsForce: depois de uma compilação parcial, a completa refaz tudo.
func (s *Service) needsForce(project string) bool {
	s.partialMu.Lock()
	defer s.partialMu.Unlock()
	f := s.partialBuilt[project]
	delete(s.partialBuilt, project)
	return f
}
