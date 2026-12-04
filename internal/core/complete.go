package core

import (
	"fmt"
	"strings"

	"overtex/internal/latex"
)

// Completions reúne as sugestões do autocompletar (S19).
type Completions struct {
	Commands     []latex.Completion `json:"commands"`
	Environments []latex.Completion `json:"environments"`
	Labels       []latex.Completion `json:"labels"`
	Citations    []latex.Completion `json:"citations"`
}

// Completions: comandos/ambientes comuns + os do projeto, rótulos e chaves do .bib.
func (s *Service) Completions(project string) (Completions, error) {
	files, err := s.filesByExt(project, ".tex")
	if err != nil {
		return Completions{}, err
	}
	var myCmds, myEnvs []latex.Completion
	for _, f := range append(files, mustFiles(s.filesByExt(project, ".sty"))...) {
		src, err := s.ReadFile(project, f)
		if err != nil {
			continue
		}
		c, e := latex.DefinedCompletions(src)
		myCmds, myEnvs = append(myCmds, c...), append(myEnvs, e...)
	}
	out := Completions{
		Commands:     latex.MergeCompletions(myCmds, latex.CommonCommands),
		Environments: latex.MergeCompletions(latex.CommonEnvironments, myEnvs),
		Labels:       []latex.Completion{},
		Citations:    []latex.Completion{},
	}
	if labels, err := s.Labels(project); err == nil {
		for _, l := range labels {
			d := kindName[l.Kind]
			if l.Context != "" {
				d += ": " + l.Context
			}
			out.Labels = append(out.Labels, latex.Completion{Label: l.Key, Detail: d})
		}
	}
	if entries, err := s.allEntries(project); err == nil {
		for _, e := range entries {
			author, _, _ := strings.Cut(e.Fields["author"], " and ")
			d := strings.TrimSpace(fmt.Sprintf("%s %s — %s", author, e.Fields["year"], e.Fields["title"]))
			out.Citations = append(out.Citations, latex.Completion{Label: e.Key, Detail: strings.Trim(d, " —{}")})
		}
	}
	return out, nil
}

var kindName = map[string]string{"figure": "Figura", "table": "Tabela", "equation": "Equação", "chapter": "Capítulo", "section": "Seção", "other": "Rótulo"}

func mustFiles(f []string, err error) []string {
	if err != nil {
		return nil
	}
	return f
}
