package core

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SearchOpts: opções da busca no projeto (S24).
type SearchOpts struct {
	CaseSensitive bool `json:"caseSensitive"`
	WholeWord     bool `json:"wholeWord"`
	Regex         bool `json:"regex"`
}

// SearchHit: uma ocorrência.
type SearchHit struct {
	File string `json:"file"`
	Line int    `json:"line"` // 1-based
	Col  int    `json:"col"`  // em caracteres (runas), 0-based
	Len  int    `json:"len"`  // em caracteres
	Text string `json:"text"` // a linha (cortada se longa)
}

// searchExts: arquivos de texto onde buscar.
var searchExts = []string{".tex", ".bib", ".sty", ".cls", ".txt", ".md"}

const maxHits = 1000

func searchRegexp(query string, o SearchOpts) (*regexp.Regexp, error) {
	if query == "" {
		return nil, errors.New("digite o que buscar")
	}
	pat := query
	if !o.Regex {
		pat = regexp.QuoteMeta(query)
	}
	if !o.CaseSensitive {
		pat = "(?i)" + pat
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		return nil, fmt.Errorf("expressão regular inválida: %v", err)
	}
	return re, nil
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// matches: posições (bytes) das ocorrências numa linha, respeitando palavra inteira.
func matches(re *regexp.Regexp, line string, o SearchOpts) [][]int {
	var out [][]int
	for _, m := range re.FindAllStringSubmatchIndex(line, -1) {
		if m[0] == m[1] {
			continue
		}
		if o.WholeWord {
			before, _ := utf8.DecodeLastRuneInString(line[:m[0]])
			after, _ := utf8.DecodeRuneInString(line[m[1]:])
			if isWordRune(before) || isWordRune(after) {
				continue
			}
		}
		out = append(out, m)
	}
	return out
}

func (s *Service) textFiles(project string) ([]string, error) {
	var all []string
	for _, ext := range searchExts {
		f, err := s.filesByExt(project, ext)
		if err != nil {
			return nil, err
		}
		all = append(all, f...)
	}
	return all, nil
}

// Search busca em todos os arquivos de texto do projeto.
func (s *Service) Search(project, query string, opts SearchOpts) ([]SearchHit, error) {
	re, err := searchRegexp(query, opts)
	if err != nil {
		return nil, err
	}
	files, err := s.textFiles(project)
	if err != nil {
		return nil, err
	}
	hits := []SearchHit{}
	for _, f := range files {
		src, err := s.ReadFile(project, f)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(src, "\n") {
			for _, m := range matches(re, line, opts) {
				text := strings.TrimRight(line, "\r")
				if utf8.RuneCountInString(text) > 240 {
					text = string([]rune(text)[:240]) + "…"
				}
				hits = append(hits, SearchHit{
					File: f, Line: i + 1, Col: utf8.RuneCountInString(line[:m[0]]),
					Len: utf8.RuneCountInString(line[m[0]:m[1]]), Text: text,
				})
				if len(hits) >= maxHits {
					return hits, nil
				}
			}
		}
	}
	return hits, nil
}

// replaceIn troca as ocorrências de src; only >= 0: só a da linha/coluna indicadas.
func replaceIn(src string, re *regexp.Regexp, repl string, o SearchOpts, onlyLine, onlyCol int) (string, int) {
	lines := strings.Split(src, "\n")
	n := 0
	for i, line := range lines {
		if onlyLine > 0 && i+1 != onlyLine {
			continue
		}
		ms := matches(re, line, o)
		if len(ms) == 0 {
			continue
		}
		var b strings.Builder
		last := 0
		for _, m := range ms {
			if onlyLine > 0 && utf8.RuneCountInString(line[:m[0]]) != onlyCol {
				continue
			}
			b.WriteString(line[last:m[0]])
			if o.Regex {
				b.Write(re.ExpandString(nil, repl, line, m))
			} else {
				b.WriteString(repl)
			}
			last = m[1]
			n++
		}
		b.WriteString(line[last:])
		lines[i] = b.String()
	}
	return strings.Join(lines, "\n"), n
}

// Replace troca uma ocorrência (file, line, col) e devolve quantas trocou (0 ou 1).
func (s *Service) Replace(project, query, repl string, opts SearchOpts, file string, line, col int) (int, error) {
	re, err := searchRegexp(query, opts)
	if err != nil {
		return 0, err
	}
	src, err := s.ReadFile(project, file)
	if err != nil {
		return 0, err
	}
	out, n := replaceIn(src, re, repl, opts, line, col)
	if n == 0 {
		return 0, errors.New("a ocorrência mudou: busque de novo")
	}
	return n, s.WriteFile(project, file, out)
}

// ReplaceAll troca em todos os arquivos; salva uma versão antes (histórico).
func (s *Service) ReplaceAll(project, query, repl string, opts SearchOpts) (int, error) {
	re, err := searchRegexp(query, opts)
	if err != nil {
		return 0, err
	}
	files, err := s.textFiles(project)
	if err != nil {
		return 0, err
	}
	_, _ = s.Snapshot(project, fmt.Sprintf("Antes de substituir “%s”", query))
	total := 0
	for _, f := range files {
		src, err := s.ReadFile(project, f)
		if err != nil {
			continue
		}
		out, n := replaceIn(src, re, repl, opts, 0, 0)
		if n == 0 {
			continue
		}
		if err := s.WriteFile(project, f, out); err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}
