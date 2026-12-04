package core

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CreateProjectFromPaths cria projeto a partir de arquivos/pastas do disco
// (arrastar pasta no desktop, S14 CA1). Pastas são lidas por inteiro.
func (s *Service) CreateProjectFromPaths(name string, paths []string) (ProjectInfo, error) {
	files, err := readPaths(paths)
	if err != nil {
		return ProjectInfo{}, err
	}
	if strings.TrimSpace(name) == "" && len(paths) > 0 {
		name = strings.TrimSuffix(filepath.Base(paths[0]), filepath.Ext(paths[0]))
	}
	return s.CreateProject(name, files)
}

// readPaths lê arquivos (zip, .tex…) e pastas; nomes ficam relativos à pasta
// de cima ("modelo/x.tex"), como no envio de pasta pelo navegador.
func readPaths(paths []string) ([]UploadFile, error) {
	var out []UploadFile
	total := 0
	add := func(name, p string, size int64) error {
		if generatedFile(name) {
			return nil
		}
		total += int(size)
		if total > maxUploadBytes || len(out) >= maxUploadFiles {
			return errors.New("template grande demais (limite 200 MB / 5000 arquivos)")
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out = append(out, UploadFile{Name: name, Data: data})
		return nil
	}
	for _, root := range paths {
		st, err := os.Stat(root)
		if err != nil {
			return nil, fmt.Errorf("não foi possível ler %q", filepath.Base(root))
		}
		if !st.IsDir() {
			if err := add(filepath.Base(root), root, st.Size()); err != nil {
				return nil, err
			}
			continue
		}
		base := filepath.Base(root)
		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if p != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "__MACOSX") {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			return add(base+"/"+filepath.ToSlash(rel), p, info.Size())
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// PDFPath devolve o PDF compilado do projeto e um nome amigável p/ salvar
// (S15 CA4). Função (não método) p/ não virar endpoint.
func PDFPath(s *Service, project string) (path, name string, err error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return "", "", err
	}
	main, err := s.mainOf(project)
	if err != nil {
		return "", "", err
	}
	base := strings.TrimSuffix(filepath.Base(main), filepath.Ext(main))
	p := filepath.Join(dir, "build", base+".pdf")
	if _, err := os.Stat(p); err != nil {
		return "", "", errors.New("ainda não há PDF: compile o documento primeiro")
	}
	name = base + ".pdf"
	if info, err := s.readMeta(project); err == nil && info.Name != "" {
		name = info.Name + ".pdf"
	}
	return p, name, nil
}
