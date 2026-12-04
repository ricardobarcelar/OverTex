package core

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"overtex/internal/latex"
	"overtex/internal/snippets"
)

var (
	imageExts      = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".pdf": true, ".eps": true}
	graphicspathRe = regexp.MustCompile(`\\graphicspath\s*\{\s*\{([^}]*)\}`)
	imageDirs      = []string{"figuras", "figures", "imagens", "images", "img", "imgs", "fig", "figs"}
)

// imageDir escolhe a pasta de imagens do projeto (relativa ao projeto).
func (s *Service) imageDir(project string) string {
	mainFile, _ := s.mainOf(project)
	mainDir := path.Dir(mainFile)
	if src, err := s.ReadFile(project, mainFile); err == nil {
		for _, line := range strings.Split(src, "\n") {
			if m := graphicspathRe.FindStringSubmatch(latex.StripComment(line)); m != nil {
				d := strings.Trim(strings.TrimSpace(m[1]), "/")
				if d != "" && !strings.Contains(d, "..") && !path.IsAbs(d) {
					return path.Clean(path.Join(mainDir, d))
				}
			}
		}
	}
	for _, d := range imageDirs {
		for _, cand := range []string{path.Join(mainDir, d), d} {
			if p, err := s.Resolve(project, cand); err == nil {
				if st, err := os.Stat(p); err == nil && st.IsDir() {
					return path.Clean(cand)
				}
			}
		}
	}
	return path.Clean(path.Join(mainDir, "figuras"))
}

// UploadImage grava uma imagem na pasta de imagens do projeto (S06).
// Devolve o caminho relativo ao projeto.
func (s *Service) UploadImage(project, name string, data []byte) (string, error) {
	if _, err := s.projectDir(project); err != nil {
		return "", err
	}
	base := path.Base(strings.ReplaceAll(name, `\`, "/"))
	ext := strings.ToLower(path.Ext(base))
	if ext == ".svg" {
		return "", errors.New("SVG não é aceito diretamente pelo LaTeX: exporte a imagem como PDF ou PNG")
	}
	if !imageExts[ext] {
		return "", fmt.Errorf("formato %q não suportado: use PNG, JPG, PDF ou EPS", ext)
	}
	stem := snippets.Slug(strings.TrimSuffix(base, path.Ext(base)))
	if stem == "" {
		stem = "imagem"
	}
	dir := s.imageDir(project)
	rel := path.Join(dir, stem+ext)
	for i := 2; ; i++ {
		p, err := s.Resolve(project, rel)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return "", err
			}
			if err := os.WriteFile(p, data, 0o644); err != nil {
				return "", err
			}
			s.touch(project)
			return rel, nil
		}
		rel = path.Join(dir, fmt.Sprintf("%s-%d%s", stem, i, ext))
	}
}

// BuildFigure gera o LaTeX da figura; Path chega relativo ao projeto e é
// convertido para relativo à pasta do arquivo principal.
func (s *Service) BuildFigure(project string, spec snippets.FigureSpec) (snippets.Snippet, error) {
	mainFile, err := s.mainOf(project)
	if err != nil {
		return snippets.Snippet{}, err
	}
	if spec.Path != "" {
		if _, err := s.Resolve(project, spec.Path); err != nil {
			return snippets.Snippet{}, err
		}
		if d := path.Dir(mainFile); d != "." {
			if rel, err := filepath.Rel(filepath.FromSlash(d), filepath.FromSlash(spec.Path)); err == nil {
				spec.Path = filepath.ToSlash(rel)
			}
		}
	}
	if src, err := s.ReadFile(project, mainFile); err == nil {
		spec.ABNT = latex.DocumentClass(src) == "abntex2"
	}
	return snippets.Figure(spec)
}

// PastedImageName: nome da imagem colada (S23), ex.: imagem-20261203-183005.png.
func PastedImageName(t time.Time) string {
	return "imagem-" + t.Format("20060102-150405") + ".png"
}
