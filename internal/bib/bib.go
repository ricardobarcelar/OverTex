// Package bib lê, busca e escreve referências BibTeX (S08).
package bib

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Entry é uma referência BibTeX.
type Entry struct {
	Type   string            `json:"type"` // article, book… (minúsculo)
	Key    string            `json:"key"`
	Fields map[string]string `json:"fields"` // nomes em minúsculo
	File   string            `json:"file,omitempty"`
	Line   int               `json:"line,omitempty"`
}

// Parse extrai entradas de um texto .bib. Ignora @comment, @string, @preamble.
// Tolerante a erros: entradas malformadas são puladas.
func Parse(src, file string) []Entry {
	var out []Entry
	i := 0
	for {
		at := strings.IndexByte(src[i:], '@')
		if at < 0 {
			return out
		}
		i += at + 1
		start := i - 1
		j := i
		for j < len(src) && (unicode.IsLetter(rune(src[j])) || src[j] == '_') {
			j++
		}
		typ := strings.ToLower(src[i:j])
		k := skipSpace(src, j)
		if typ == "" || k >= len(src) || (src[k] != '{' && src[k] != '(') {
			continue
		}
		closeCh := byte('}')
		if src[k] == '(' {
			closeCh = ')'
		}
		body, end, ok := balanced(src, k, src[k], closeCh)
		if !ok {
			return out
		}
		i = end
		if typ == "comment" || typ == "string" || typ == "preamble" {
			continue
		}
		key, rest, ok := strings.Cut(body, ",")
		if !ok {
			continue
		}
		e := Entry{Type: typ, Key: strings.TrimSpace(key), Fields: parseFields(rest), File: file, Line: 1 + strings.Count(src[:start], "\n")}
		if e.Key != "" {
			out = append(out, e)
		}
	}
}

func skipSpace(s string, i int) int {
	for i < len(s) && unicode.IsSpace(rune(s[i])) {
		i++
	}
	return i
}

// balanced devolve o conteúdo entre open (em s[i]) e o fechamento correspondente.
func balanced(s string, i int, open, close byte) (string, int, bool) {
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return s[i+1 : j], j + 1, true
			}
		}
	}
	return "", len(s), false
}

func parseFields(s string) map[string]string {
	f := map[string]string{}
	i := 0
	for i < len(s) {
		i = skipSpace(s, i)
		eq := strings.IndexByte(s[i:], '=')
		if eq < 0 {
			break
		}
		name := strings.ToLower(strings.TrimSpace(strings.Trim(s[i:i+eq], ", \n\t")))
		i = skipSpace(s, i+eq+1)
		if i >= len(s) {
			break
		}
		var val string
		var parts []string
		for {
			switch {
			case i < len(s) && s[i] == '{':
				v, end, ok := balanced(s, i, '{', '}')
				if !ok {
					return f
				}
				parts, i = append(parts, v), end
			case i < len(s) && s[i] == '"':
				end := i + 1
				depth := 0
				for end < len(s) && (s[end] != '"' || depth > 0) {
					switch s[end] {
					case '{':
						depth++
					case '}':
						depth--
					case '\\':
						end++
					}
					end++
				}
				parts = append(parts, s[i+1:min(end, len(s))])
				i = end + 1
			default:
				end := i
				for end < len(s) && s[end] != ',' && s[end] != '#' && !unicode.IsSpace(rune(s[end])) {
					end++
				}
				parts, i = append(parts, s[i:end]), end
			}
			i = skipSpace(s, i)
			if i < len(s) && s[i] == '#' { // concatenação
				i = skipSpace(s, i+1)
				continue
			}
			break
		}
		val = strings.Join(parts, "")
		if name != "" {
			f[name] = strings.Join(strings.Fields(val), " ")
		}
		if c := strings.IndexByte(s[i:], ','); c >= 0 {
			i += c + 1
		} else {
			break
		}
	}
	return f
}

var accentFold = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "ê", "e", "è", "e", "ë", "e",
	"í", "i", "î", "i", "ì", "i", "ï", "i", "ó", "o", "ô", "o", "õ", "o", "ò", "o", "ö", "o",
	"ú", "u", "û", "u", "ù", "u", "ü", "u", "ç", "c", "ñ", "n",
	`\'`, "", `\~`, "", `\^`, "", "\\`", "", `\"`, "", `\c`, "", "{", "", "}", "",
)

// Fold normaliza para busca: minúsculo, sem acento, sem chaves/acentos LaTeX.
func Fold(s string) string { return accentFold.Replace(strings.ToLower(s)) }

// Search filtra por termos (todos precisam casar). field: all|author|title|year|journal.
func Search(entries []Entry, query, field string) []Entry {
	terms := strings.Fields(Fold(query))
	if len(terms) == 0 {
		return entries
	}
	var out []Entry
	for _, e := range entries {
		hay := haystack(e, field)
		match := true
		for _, t := range terms {
			if !strings.Contains(hay, t) {
				match = false
				break
			}
		}
		if match {
			out = append(out, e)
		}
	}
	return out
}

func haystack(e Entry, field string) string {
	f := e.Fields
	switch field {
	case "author":
		return Fold(f["author"] + " " + f["editor"])
	case "title":
		return Fold(f["title"] + " " + f["booktitle"])
	case "year":
		return Fold(f["year"] + " " + f["date"])
	case "journal":
		return Fold(f["journal"] + " " + f["journaltitle"] + " " + f["booktitle"] + " " + f["publisher"] + " " + f["school"] + " " + f["institution"])
	}
	return Fold(strings.Join([]string{e.Key, f["author"], f["editor"], f["title"], f["year"], f["date"], f["journal"],
		f["journaltitle"], f["booktitle"], f["publisher"], f["school"], f["institution"]}, " "))
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// MakeKey gera chave "sobrenomeano" única (sufixo a, b, c… se já existe).
func MakeKey(e Entry, existing map[string]bool) string {
	author := e.Fields["author"]
	if author == "" {
		author = e.Fields["editor"]
	}
	first, _, _ := strings.Cut(author, " and ")
	surname := first
	if last, _, ok := strings.Cut(first, ","); ok {
		surname = last
	} else if parts := strings.Fields(first); len(parts) > 0 {
		surname = parts[len(parts)-1]
	}
	base := nonAlnum.ReplaceAllString(Fold(surname), "")
	if base == "" {
		base = nonAlnum.ReplaceAllString(Fold(firstWord(e.Fields["title"])), "")
	}
	if base == "" {
		base = "ref"
	}
	year := e.Fields["year"]
	if year == "" && len(e.Fields["date"]) >= 4 {
		year = e.Fields["date"][:4]
	}
	key := base + nonAlnum.ReplaceAllString(year, "")
	if !existing[key] {
		return key
	}
	for c := 'a'; c <= 'z'; c++ {
		if k := key + string(c); !existing[k] {
			return k
		}
	}
	return fmt.Sprintf("%s-%d", key, len(existing))
}

func firstWord(s string) string {
	for _, w := range strings.Fields(s) {
		if len(w) > 3 {
			return w
		}
	}
	return ""
}

// fieldOrder: ordem convencional dos campos ao escrever.
var fieldOrder = []string{"author", "editor", "title", "subtitle", "booktitle", "journal", "journaltitle", "school",
	"institution", "organization", "publisher", "address", "location", "edition", "volume", "number", "pages",
	"chapter", "type", "year", "month", "date", "doi", "isbn", "issn", "url", "urlaccessdate", "urldate", "note"}

// Format escreve a entrada em BibTeX.
func Format(e Entry) string {
	var b strings.Builder
	fmt.Fprintf(&b, "@%s{%s,\n", e.Type, e.Key)
	seen := map[string]bool{}
	var names []string
	for _, n := range fieldOrder {
		if strings.TrimSpace(e.Fields[n]) != "" {
			names = append(names, n)
			seen[n] = true
		}
	}
	var extra []string
	for n, v := range e.Fields {
		if !seen[n] && strings.TrimSpace(v) != "" {
			extra = append(extra, n)
		}
	}
	sort.Strings(extra)
	names = append(names, extra...)
	w := 0
	for _, n := range names {
		w = max(w, len(n))
	}
	for i, n := range names {
		sep := ","
		if i == len(names)-1 {
			sep = ""
		}
		fmt.Fprintf(&b, "  %-*s = {%s}%s\n", w, n, strings.TrimSpace(e.Fields[n]), sep)
	}
	b.WriteString("}\n")
	return b.String()
}
