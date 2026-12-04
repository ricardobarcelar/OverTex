package core

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"overtex/internal/history"
	"overtex/internal/latex"
	"overtex/internal/snippets"
)

// Comment: um \todo do projeto (S27).
type Comment struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

var todoRe = regexp.MustCompile(`\\todo\s*(?:\[[^\]]*\])?\s*\{`)

// CommentSnippet: LaTeX do comentário + pacote todonotes.
func (s *Service) CommentSnippet(text string) snippets.Snippet { return snippets.Todo(text) }

// Comments lista os \todo de todos os .tex.
func (s *Service) Comments(project string) ([]Comment, error) {
	files, err := s.filesByExt(project, ".tex")
	if err != nil {
		return nil, err
	}
	out := []Comment{}
	for _, f := range files {
		src, err := s.ReadFile(project, f)
		if err != nil {
			continue
		}
		for i, raw := range strings.Split(src, "\n") {
			line := latex.StripComment(raw)
			for _, m := range todoRe.FindAllStringIndex(line, -1) {
				if arg, ok := braceArgAt(line, m[1]-1); ok {
					out = append(out, Comment{File: f, Line: i + 1, Text: arg})
				}
			}
		}
	}
	return out, nil
}

// ResolveComment remove o \todo{text} da linha.
func (s *Service) ResolveComment(project, file string, line int, text string) error {
	src, err := s.ReadFile(project, file)
	if err != nil {
		return err
	}
	lines := strings.Split(src, "\n")
	if line < 1 || line > len(lines) {
		return errors.New("o comentário mudou de lugar: atualize a lista")
	}
	l := lines[line-1]
	for _, m := range todoRe.FindAllStringIndex(l, -1) {
		arg, ok := braceArgAt(l, m[1]-1)
		if !ok || arg != text {
			continue
		}
		end := m[1] + len(arg) + 1
		before, after := strings.TrimRight(l[:m[0]], " \t"), l[end:]
		if before != "" && after != "" && !strings.HasPrefix(after, " ") {
			before += " "
		}
		if strings.TrimSpace(before+after) == "" {
			lines = append(lines[:line-1], lines[line:]...) // linha só com o comentário
		} else {
			lines[line-1] = before + after
		}
		return s.WriteFile(project, file, strings.Join(lines, "\n"))
	}
	return errors.New("o comentário mudou de lugar: atualize a lista")
}

// braceArgAt: conteúdo de {...} balanceado a partir de open.
func braceArgAt(s string, open int) (string, bool) {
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

// ErrNoLatexdiff: falta o latexdiff (S30 instala).
var ErrNoLatexdiff = errors.New("Para o PDF com diferenças falta o latexdiff (Preferências → Ferramentas)")

// DiffPDF gera build/<principal>-diferencas.pdf: o texto atual comparado com a
// versão id (novos trechos sublinhados em azul, removidos riscados em vermelho).
func (s *Service) DiffPDF(project, id string) (string, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return "", err
	}
	mainFile, err := s.mainOf(project)
	if err != nil {
		return "", err
	}
	if _, err := s.Tools.LookPath("latexdiff"); err != nil {
		return "", ErrNoLatexdiff
	}
	tmp, err := os.MkdirTemp("", "overtex-diff-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	oldDir, newDir := filepath.Join(tmp, "antes"), filepath.Join(tmp, "agora")
	if err := history.Export(dir, id, oldDir); err != nil {
		return "", err
	}
	if err := copyProject(dir, newDir); err != nil {
		return "", err
	}
	mainDir := filepath.FromSlash(path.Dir(mainFile))
	const diffName = ".overtex-diferencas.tex"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd, err := s.Tools.Command(ctx, "latexdiff", "--flatten", "--encoding=utf8",
		filepath.Join(oldDir, filepath.FromSlash(mainFile)), filepath.Join(newDir, filepath.FromSlash(mainFile)))
	if err != nil {
		return "", ErrNoLatexdiff
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("latexdiff falhou: %v %s", err, tailText(stderr.String(), 400))
	}
	if err := os.WriteFile(filepath.Join(newDir, mainDir, diffName), out, 0o644); err != nil {
		return "", err
	}
	r := s.compiler.CompileWith(ctx, newDir, mainFile, latex.Options{Source: diffName, Force: true})
	if r.PDF == "" {
		return "", fmt.Errorf("não foi possível compilar o PDF com diferenças: %s", r.Message)
	}
	base := strings.TrimSuffix(path.Base(mainFile), path.Ext(mainFile))
	rel := path.Join(latex.BuildDir, base+"-diferencas.pdf")
	if err := os.MkdirAll(filepath.Join(dir, latex.BuildDir), 0o755); err != nil {
		return "", err
	}
	return rel, copyPlain(filepath.Join(newDir, filepath.FromSlash(r.PDF)), filepath.Join(dir, filepath.FromSlash(rel)))
}

// copyProject copia o projeto sem .git e build/.
func copyProject(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			if rel != "." && (d.Name() == ".git" || rel == latex.BuildDir) {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		return copyPlain(p, filepath.Join(dst, rel))
	})
}

func copyPlain(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}
