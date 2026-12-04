package core

import "overtex/internal/visual"

// VisualParse converte LaTeX no documento do editor visual (S09).
func (s *Service) VisualParse(src string) visual.Node { return visual.Parse(src) }

// VisualRender converte o documento do editor visual em LaTeX (S09).
func (s *Service) VisualRender(doc visual.Node) string { return visual.Render(doc) }

// VisualInline converte um trecho LaTeX (citação, referência, $…$) em nós inline.
func (s *Service) VisualInline(src string) []visual.Node { return visual.ParseInline(src) }
