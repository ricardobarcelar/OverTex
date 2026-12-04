package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"overtex/internal/latex"
)

// ErrNoPandoc: falta o pandoc para exportar (a interface oferece instalar).
var ErrNoPandoc = errors.New("Para exportar para Word falta o pandoc. Clique em Instalar (Preferências → Ferramentas)")

// ExportWord gera build/<principal>.docx com pandoc (S21) e devolve o caminho
// relativo ao projeto.
func (s *Service) ExportWord(project string) (string, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return "", err
	}
	mainFile, err := s.mainOf(project)
	if err != nil {
		return "", err
	}
	if _, err := s.Tools.LookPath("pandoc"); err != nil {
		return "", ErrNoPandoc
	}
	src, err := s.ReadFile(project, mainFile)
	if err != nil {
		return "", err
	}
	base := strings.TrimSuffix(path.Base(mainFile), path.Ext(mainFile))
	rel := path.Join("build", base+".docx")
	out := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	workDir := filepath.Join(dir, filepath.FromSlash(path.Dir(mainFile)))
	args := []string{path.Base(mainFile), "-f", "latex", "-t", "docx", "-o", out,
		"--resource-path=" + strings.Join([]string{workDir, dir}, string(os.PathListSeparator))}
	if bibs, err := s.filesByExt(project, ".bib"); err == nil && len(bibs) > 0 {
		args = append(args, "--citeproc")
		for _, b := range bibs {
			args = append(args, "--bibliography", filepath.Join(dir, filepath.FromSlash(b)))
		}
		if latex.DocLanguage(src) == "pt-BR" {
			if csl, err := s.Tools.ABNTCSLPath(); err == nil {
				args = append(args, "--csl", csl)
			}
		}
	}
	if latex.DocLanguage(src) == "pt-BR" {
		args = append(args, "-M", "lang=pt-BR")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd, err := s.Tools.Command(ctx, "pandoc", args...)
	if err != nil {
		return "", ErrNoPandoc
	}
	cmd.Dir = workDir
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("falha ao exportar para Word: %v\n%s", err, tailText(string(b), 600))
	}
	return rel, nil
}

// ProjectFilePath: caminho absoluto de um arquivo gerado (build/...) e o nome
// sugerido para salvar (nome do projeto + extensão).
func ProjectFilePath(s *Service, project, rel string) (abs, name string, err error) {
	abs, err = s.Resolve(project, rel)
	if err != nil {
		return "", "", err
	}
	if _, err := os.Stat(abs); err != nil {
		return "", "", errors.New("arquivo ainda não gerado")
	}
	name = path.Base(rel)
	if info, err := s.readMeta(project); err == nil && info.Name != "" {
		name = info.Name + path.Ext(rel)
	}
	return abs, name, nil
}

func tailText(s string, n int) string {
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}
