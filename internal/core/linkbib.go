package core

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LinkedBib: arquivo .bib externo mantido em sincronia com o projeto (S22).
type LinkedBib struct {
	Source string    `json:"source"` // caminho absoluto no disco
	Target string    `json:"target"` // relativo ao projeto
	Synced time.Time `json:"synced"`
	Error  string    `json:"error,omitempty"`
}

// LinkBib vincula um .bib externo (ex.: exportação automática do Zotero) e já copia.
func (s *Service) LinkBib(project, source string) (LinkedBib, error) {
	info, err := s.readMeta(project)
	if err != nil {
		return LinkedBib{}, err
	}
	source = strings.TrimSpace(source)
	if !filepath.IsAbs(source) || !strings.EqualFold(filepath.Ext(source), ".bib") {
		return LinkedBib{}, errors.New("escolha um arquivo .bib (caminho completo)")
	}
	if st, err := os.Stat(source); err != nil || st.IsDir() {
		return LinkedBib{}, fmt.Errorf("arquivo não encontrado: %s", source)
	}
	// a cópia substitui o .bib do projeto: guarda a versão atual no histórico
	_, _ = s.Snapshot(project, "Antes de vincular a bibliografia")
	info.LinkedBib = &LinkedBib{Source: source, Target: s.bibTarget(project)}
	if err := s.writeMeta(info); err != nil {
		return LinkedBib{}, err
	}
	return s.SyncBib(project)
}

// UnlinkBib para a sincronização (a cópia no projeto fica).
func (s *Service) UnlinkBib(project string) error {
	info, err := s.readMeta(project)
	if err != nil {
		return err
	}
	info.LinkedBib = nil
	return s.writeMeta(info)
}

// SyncBib copia o .bib externo para o projeto se mudou. Sem vínculo: Source "".
func (s *Service) SyncBib(project string) (LinkedBib, error) {
	info, err := s.readMeta(project)
	if err != nil || info.LinkedBib == nil {
		return LinkedBib{}, err
	}
	lb := info.LinkedBib
	data, err := os.ReadFile(lb.Source)
	if err != nil {
		lb.Error = "arquivo vinculado não encontrado: " + lb.Source
		_ = s.writeMeta(info)
		return *lb, errors.New(lb.Error)
	}
	dst, err := s.Resolve(project, lb.Target)
	if err != nil {
		return *lb, err
	}
	if cur, err := os.ReadFile(dst); err != nil || !bytes.Equal(cur, data) {
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return *lb, err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return *lb, err
		}
	}
	lb.Synced, lb.Error = time.Now(), ""
	return *lb, s.writeMeta(info)
}
