package visual

import (
	"strings"

	"overtex/internal/snippets"
)

// Render converte o documento visual de volta em LaTeX.
func Render(doc Node) string {
	var b strings.Builder
	b.WriteString(doc.str("lead"))
	for i, n := range doc.Content {
		txt, generated := blockText(n)
		if generated && strings.TrimSpace(txt) == "" {
			continue
		}
		sep := n.str("sep")
		last := i == len(doc.Content)-1
		if sep == "" && !last {
			sep = "\n\n"
		}
		if !last && n.Type == "paragraph" && doc.Content[i+1].Type == "paragraph" && strings.Count(sep, "\n") < 2 {
			sep = "\n\n"
		}
		if generated && last && sep == "" {
			sep = "\n"
		}
		b.WriteString(txt)
		b.WriteString(sep)
	}
	return b.String()
}

// blockText devolve o texto original (bloco não editado) ou o gerado.
func blockText(n Node) (string, bool) {
	src, hasSrc := n.Attrs["src"].(string)
	if n.Type == "raw" {
		return src, false
	}
	if hasSrc && n.str("h") != "" && n.str("h") == hashOf(n) {
		return src, false
	}
	out, ok := generate(n)
	if !ok {
		return src, false
	}
	return out, true
}

func generate(n Node) (string, bool) {
	switch n.Type {
	case "paragraph":
		return renderInline(n.Content), true
	case "heading":
		cmd := n.str("cmd")
		if !headingCmds[cmd] {
			cmd = "section"
		}
		star := ""
		if n.boolean("star") {
			star = "*"
		}
		s := `\` + cmd + star + "{" + renderInline(n.Content) + "}"
		if l := n.str("label"); l != "" {
			s += "\n" + `\label{` + l + "}"
		}
		return s, true
	case "list":
		return renderList(n, ""), len(n.Content) > 0
	case "container":
		inner := Node{Type: "doc", Attrs: map[string]any{"lead": n.str("lead")}, Content: n.Content}
		body := Render(inner)
		if body != "" && !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		return n.str("open") + "\n" + body + n.str("close"), true
	case "table":
		var spec snippets.TableSpec
		if !decode(n.Attrs["spec"], &spec) {
			return "", false
		}
		s, err := snippets.Table(spec)
		return strings.TrimRight(s.Latex, "\n"), err == nil
	case "figure":
		var spec snippets.FigureSpec
		if !decode(n.Attrs["spec"], &spec) {
			return "", false
		}
		s, err := snippets.Figure(spec)
		return strings.TrimRight(s.Latex, "\n"), err == nil
	case "equation":
		var spec snippets.EquationSpec
		if !decode(n.Attrs["spec"], &spec) {
			return "", false
		}
		s, err := snippets.Equation(spec)
		return strings.TrimRight(s.Latex, "\n"), err == nil
	}
	return "", false
}

// renderList gera itemize/enumerate; sub-listas recuam 2 espaços por nível (S16).
func renderList(n Node, indent string) string {
	kind := n.str("kind")
	if kind != "enumerate" {
		kind = "itemize"
	}
	var b strings.Builder
	b.WriteString(indent + `\begin{` + kind + "}\n")
	for _, it := range n.Content {
		text, subs := it.Content, []Node(nil)
		if len(it.Content) > 0 && it.Content[0].Type == "paragraph" {
			text = it.Content[0].Content
			for _, c := range it.Content[1:] {
				if c.Type == "list" {
					subs = append(subs, c)
				}
			}
		}
		b.WriteString(indent + `  \item ` + renderInline(text) + "\n")
		for _, sub := range subs {
			b.WriteString(renderList(sub, indent+"  ") + "\n")
		}
	}
	b.WriteString(indent + `\end{` + kind + "}")
	return b.String()
}
