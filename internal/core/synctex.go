package core

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"time"

	"overtex/internal/latex"
)

// SyncSource é o lugar no texto que gerou um ponto do PDF (S17).
type SyncSource struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

var errNoSync = errors.New("compile o documento primeiro para ligar o PDF ao texto")

func (s *Service) synctex(project string, args ...string) (string, string, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return "", "", err
	}
	pdf, _, err := PDFPath(s, project)
	if err != nil {
		return "", "", errNoSync
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for i, a := range args {
		args[i] = strings.ReplaceAll(a, "{pdf}", pdf)
	}
	cmd, err := s.Tools.Command(ctx, "synctex", args...)
	if err != nil {
		return "", "", errors.New("SyncTeX não encontrado (vem com o LaTeX)")
	}
	cmd.Dir = filepath.Dir(pdf)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", "", errNoSync
	}
	return string(out), dir, nil
}

// SyncToSource: ponto do PDF (página, x, y em pontos a partir do topo) → arquivo e linha.
func (s *Service) SyncToSource(project string, page int, x, y float64) (SyncSource, error) {
	out, dir, err := s.synctex(project, "edit", "-o", fmt.Sprintf("%d:%.2f:%.2f:{pdf}", page, x, y))
	if err != nil {
		return SyncSource{}, err
	}
	file, line, ok := latex.ParseSyncEdit(out)
	if !ok {
		return SyncSource{}, errors.New("não achei o texto deste ponto do PDF")
	}
	rel, err := filepath.Rel(dir, filepath.Clean(file))
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return SyncSource{}, errors.New("este trecho vem do modelo (classe/pacote), não do seu texto")
	}
	rel = filepath.ToSlash(rel)
	if path.Base(rel) == PartialFile { // PDF parcial (S26): mesmas linhas do principal
		if m, err := s.mainOf(project); err == nil {
			rel = m
		}
	}
	return SyncSource{File: rel, Line: line}, nil
}

// SyncToPDF: arquivo e linha → trecho no PDF.
func (s *Service) SyncToPDF(project, file string, line int) (latex.SyncBox, error) {
	p, err := s.Resolve(project, file)
	if err != nil {
		return latex.SyncBox{}, err
	}
	out, _, err := s.synctex(project, "view", "-i", fmt.Sprintf("%d:0:%s", line, p), "-o", "{pdf}")
	if err != nil {
		return latex.SyncBox{}, err
	}
	b, ok := latex.ParseSyncView(out)
	if !ok {
		return latex.SyncBox{}, errors.New("esta linha não aparece no PDF (compile de novo?)")
	}
	return b, nil
}
