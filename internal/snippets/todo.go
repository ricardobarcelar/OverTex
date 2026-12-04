package snippets

import "strings"

// Todo gera um comentário de revisão na margem (S27): \todo{texto}.
func Todo(text string) Snippet {
	t := strings.Join(strings.Fields(text), " ")
	if t == "" {
		t = "comentário"
	}
	return Snippet{Latex: `\todo{` + EscapeText(t) + `}`, Packages: []string{"todonotes"}}
}
