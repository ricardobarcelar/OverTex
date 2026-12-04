// Package testkit tem utilidades de teste (fixtures de template em testdata/).
package testkit

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
)

// Root devolve a raiz do repositório.
func Root() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(f), "..", "..")
}

// TemplateDir devolve testdata/templates/<name>.
func TemplateDir(name string) string {
	return filepath.Join(Root(), "testdata", "templates", name)
}

// ZipDir compacta dir; prefix (ex.: "modelo/") simula a pasta raiz do zip.
// extra acrescenta entradas arbitrárias (ex.: caminhos maliciosos).
func ZipDir(dir, prefix string, extra map[string]string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		w, err := zw.Create(path.Join(prefix, filepath.ToSlash(rel)))
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err != nil {
		return nil, err
	}
	for name, content := range extra {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		w.Write([]byte(content))
	}
	err = zw.Close()
	return buf.Bytes(), err
}
