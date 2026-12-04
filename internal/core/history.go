package core

import "overtex/internal/history"

// Snapshot salva uma versão do projeto se houve mudança (S10).
// message vazio = versão automática. Devolve nil quando nada mudou.
func (s *Service) Snapshot(project, message string) (*history.Version, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return nil, err
	}
	v, created, err := history.Snapshot(dir, message)
	if err != nil || !created {
		return nil, err
	}
	s.backupAfterSnapshot(project) // S29
	return &v, nil
}

// History lista as versões, mais recentes primeiro.
func (s *Service) History(project string) ([]history.Version, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return nil, err
	}
	return history.List(dir)
}

// VersionDiff mostra o que mudou na versão em relação à anterior.
func (s *Service) VersionDiff(project, id string) ([]history.FileDiff, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return nil, err
	}
	return history.Diff(dir, id)
}

// RestoreFile volta um arquivo ao conteúdo da versão (cria nova versão).
func (s *Service) RestoreFile(project, id, rel string) (history.Version, error) {
	if _, err := s.Resolve(project, rel); err != nil {
		return history.Version{}, err
	}
	dir, _ := s.projectDir(project)
	v, err := history.RestoreFile(dir, id, rel)
	if err == nil {
		s.touch(project)
	}
	return v, err
}

// RestoreVersion volta o projeto inteiro à versão (cria nova versão).
func (s *Service) RestoreVersion(project, id string) (history.Version, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return history.Version{}, err
	}
	v, err := history.RestoreVersion(dir, id)
	if err == nil {
		s.touch(project)
	}
	return v, err
}
