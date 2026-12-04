package core

import "overtex/internal/latex"

// WordCount conta as palavras do documento todo (S20).
func (s *Service) WordCount(project string) (latex.WordCount, error) {
	if _, err := s.projectDir(project); err != nil {
		return latex.WordCount{}, err
	}
	mainFile, err := s.mainOf(project)
	if err != nil {
		return latex.WordCount{}, err
	}
	read := func(rel string) (string, error) { return s.ReadFile(project, rel) }
	wc := latex.CountWords(latex.Flatten(mainFile, read))
	// liga cada parte à sua linha no sumário (mesma ordem de leitura)
	var heads []latex.Section
	kind := "section"
	for _, sec := range latex.Outline(mainFile, read) {
		if sec.Kind == "chapter" {
			kind = "chapter"
			break
		}
	}
	for _, sec := range latex.Outline(mainFile, read) {
		if sec.Kind == kind {
			heads = append(heads, sec)
		}
	}
	off := len(wc.Parts) - len(heads)
	for i, h := range heads {
		if off >= 0 && i+off < len(wc.Parts) && wc.Parts[i+off].Title == h.Title {
			wc.Parts[i+off].File, wc.Parts[i+off].Line = h.File, h.Line
		}
	}
	return wc, nil
}
