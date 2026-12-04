package tools

import (
	_ "embed"
	"os"
	"path/filepath"
)

// ABNTCSL: estilo de citação ABNT (Citation Style Language, CC BY-SA 3.0,
// github.com/citation-style-language/styles) usado na exportação Word (S21).
//
//go:embed abnt.csl
var ABNTCSL []byte

// ABNTCSLPath grava o estilo na pasta de dados (se preciso) e devolve o caminho.
func (m *Manager) ABNTCSLPath() (string, error) {
	p := filepath.Join(m.Dir, "abnt.csl")
	if b, err := os.ReadFile(p); err == nil && len(b) == len(ABNTCSL) {
		return p, nil
	}
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return "", err
	}
	return p, os.WriteFile(p, ABNTCSL, 0o644)
}
