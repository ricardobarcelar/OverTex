// Package visual converte LaTeX ↔ documento do editor visual (S09, D-014).
//
// O documento segue o formato JSON do ProseMirror. Cada bloco guarda o texto
// original (attrs.src), o espaço que o segue (attrs.sep) e um resumo do
// modelo (attrs.h). Ao voltar para LaTeX, bloco não editado (resumo igual)
// devolve o texto original byte a byte; bloco editado é gerado de novo.
package visual

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sort"
)

// Node é um nó no formato JSON do ProseMirror.
type Node struct {
	Type    string         `json:"type"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []Node         `json:"content,omitempty"`
	Text    string         `json:"text,omitempty"`
	Marks   []Mark         `json:"marks,omitempty"`
}

// Mark é uma marca de texto (bold, italic, emph, code).
type Mark struct {
	Type string `json:"type"`
}

func (n Node) str(k string) string {
	if v, ok := n.Attrs[k].(string); ok {
		return v
	}
	return ""
}

func (n Node) boolean(k string) bool {
	v, _ := n.Attrs[k].(bool)
	return v
}

// hashOf resume o modelo do bloco (sem src/sep/h) de forma estável.
func hashOf(n Node) string {
	b, _ := json.Marshal(n)
	var g any
	_ = json.Unmarshal(b, &g)
	c, _ := json.Marshal(canon(g, true))
	h := fnv.New64a()
	h.Write(c)
	return fmt.Sprintf("%x", h.Sum64())
}

// canon normaliza um nó genérico: tira src/sep/h e valores vazios dos attrs,
// junta textos vizinhos com as mesmas marcas e ordena marcas.
func canon(v any, isNode bool) any {
	m, ok := v.(map[string]any)
	if !ok || !isNode {
		return v
	}
	out := map[string]any{"type": m["type"]}
	if a, ok := m["attrs"].(map[string]any); ok {
		ca := map[string]any{}
		for k, x := range a {
			if k == "src" || k == "sep" || k == "h" || isZero(x) {
				continue
			}
			ca[k] = x
		}
		if len(ca) > 0 {
			out["attrs"] = ca
		}
	}
	if t, ok := m["text"].(string); ok && t != "" {
		out["text"] = t
	}
	if ms, ok := m["marks"].([]any); ok && len(ms) > 0 {
		var names []string
		for _, x := range ms {
			if mm, ok := x.(map[string]any); ok {
				names = append(names, fmt.Sprint(mm["type"]))
			}
		}
		sort.Strings(names)
		out["marks"] = names
	}
	if cs, ok := m["content"].([]any); ok && len(cs) > 0 {
		var merged []any
		for _, c := range cs {
			cc := canon(c, true).(map[string]any)
			if n := len(merged); n > 0 && cc["type"] == "text" {
				prev := merged[n-1].(map[string]any)
				if prev["type"] == "text" && fmt.Sprint(prev["marks"]) == fmt.Sprint(cc["marks"]) {
					prev["text"] = fmt.Sprint(prev["text"]) + fmt.Sprint(cc["text"])
					continue
				}
			}
			merged = append(merged, cc)
		}
		out["content"] = merged
	}
	return out
}

func isZero(x any) bool {
	switch v := x.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case bool:
		return !v
	case float64:
		return v == 0
	}
	return false
}

func text(s string, marks []string) Node {
	n := Node{Type: "text", Text: s}
	for _, m := range marks {
		n.Marks = append(n.Marks, Mark{Type: m})
	}
	return n
}

// decode converte attrs genéricos (JSON) numa struct.
func decode(v any, out any) bool {
	if v == nil {
		return false
	}
	b, err := json.Marshal(v)
	return err == nil && json.Unmarshal(b, out) == nil
}
