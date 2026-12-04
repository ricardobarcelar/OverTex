package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"overtex/internal/bib"
	"overtex/internal/latex"
)

// ---------- arquivos do projeto ----------

// filesByExt lista arquivos (relativos) com a extensão dada, fora de build/.
func (s *Service) filesByExt(project, ext string) ([]string, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return nil, err
	}
	var out []string
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != dir && (strings.HasPrefix(d.Name(), ".") || d.Name() == latex.BuildDir) {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(p), ext) {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}

// ---------- referências (S08) ----------

func (s *Service) allEntries(project string) ([]bib.Entry, error) {
	files, err := s.filesByExt(project, ".bib")
	if err != nil {
		return nil, err
	}
	var out []bib.Entry
	for _, f := range files {
		src, err := s.ReadFile(project, f)
		if err != nil {
			continue
		}
		out = append(out, bib.Parse(src, f)...)
	}
	return out, nil
}

// References lista/busca referências de todos os .bib. field: all|author|title|year|journal.
func (s *Service) References(project, query, field string) ([]bib.Entry, error) {
	all, err := s.allEntries(project)
	if err != nil {
		return nil, err
	}
	out := bib.Search(all, query, field)
	if out == nil {
		out = []bib.Entry{}
	}
	return out, nil
}

var (
	bibliographyRe   = regexp.MustCompile(`\\bibliography\s*\{([^}]*)\}`)
	addbibresourceRe = regexp.MustCompile(`\\addbibresource\s*(?:\[[^\]]*\])?\s*\{([^}]*)\}`)
)

// bibTarget escolhe o .bib onde gravar novas referências.
func (s *Service) bibTarget(project string) string {
	mainFile, _ := s.mainOf(project)
	mainDir := path.Dir(mainFile)
	if src, err := s.ReadFile(project, mainFile); err == nil {
		for _, line := range strings.Split(src, "\n") {
			line = latex.StripComment(line)
			if m := addbibresourceRe.FindStringSubmatch(line); m != nil {
				return path.Join(mainDir, strings.TrimSpace(m[1]))
			}
			if m := bibliographyRe.FindStringSubmatch(line); m != nil {
				first, _, _ := strings.Cut(m[1], ",")
				first = strings.TrimSpace(first)
				if path.Ext(first) == "" {
					first += ".bib"
				}
				return path.Join(mainDir, first)
			}
		}
	}
	if files, _ := s.filesByExt(project, ".bib"); len(files) > 0 {
		return files[0]
	}
	return path.Join(mainDir, "referencias.bib")
}

func (s *Service) appendBib(project string, entries []bib.Entry) error {
	target := s.bibTarget(project)
	cur, _ := s.ReadFile(project, target)
	var b strings.Builder
	b.WriteString(cur)
	for _, e := range entries {
		if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n\n") {
			if !strings.HasSuffix(b.String(), "\n") {
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
		b.WriteString(bib.Format(e))
	}
	return s.WriteFile(project, target, b.String())
}

func (s *Service) existingKeys(project string) (map[string]bool, error) {
	all, err := s.allEntries(project)
	if err != nil {
		return nil, err
	}
	keys := map[string]bool{}
	for _, e := range all {
		keys[e.Key] = true
	}
	return keys, nil
}

// AddReference grava nova referência (chave gerada) e a devolve (S08 CA3).
func (s *Service) AddReference(project string, e bib.Entry) (bib.Entry, error) {
	e.Type = strings.ToLower(strings.TrimSpace(e.Type))
	if e.Type == "" {
		e.Type = "misc"
	}
	clean := map[string]string{}
	for k, v := range e.Fields {
		if v = strings.TrimSpace(v); v != "" {
			clean[strings.ToLower(k)] = v
		}
	}
	e.Fields = clean
	if e.Fields["title"] == "" {
		return bib.Entry{}, errors.New("informe ao menos o título")
	}
	keys, err := s.existingKeys(project)
	if err != nil {
		return bib.Entry{}, err
	}
	e.Key = bib.MakeKey(e, keys)
	e.File = s.bibTarget(project)
	return e, s.appendBib(project, []bib.Entry{e})
}

// ImportBibTeX acrescenta entradas coladas; chaves repetidas são renomeadas (S08 CA6).
func (s *Service) ImportBibTeX(project, text string) ([]string, error) {
	entries := bib.Parse(text, "")
	if len(entries) == 0 {
		return nil, errors.New("nenhuma referência BibTeX válida encontrada no texto colado")
	}
	keys, err := s.existingKeys(project)
	if err != nil {
		return nil, err
	}
	var out []string
	for i := range entries {
		if keys[entries[i].Key] {
			entries[i].Key = bib.MakeKey(entries[i], keys)
		}
		keys[entries[i].Key] = true
		out = append(out, entries[i].Key)
	}
	return out, s.appendBib(project, entries)
}

var doiRe = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)

// LookupDOI busca os dados de um DOI em doi.org (BibTeX). Não grava (S08 CA7).
func (s *Service) LookupDOI(doi string) (bib.Entry, error) {
	doi = strings.TrimSpace(doi)
	for _, p := range []string{"https://doi.org/", "http://doi.org/", "https://dx.doi.org/", "doi:", "DOI:"} {
		doi = strings.TrimPrefix(doi, p)
	}
	doi = strings.TrimSpace(doi)
	if !doiRe.MatchString(doi) {
		return bib.Entry{}, errors.New("DOI inválido: use o formato 10.xxxx/yyyy")
	}
	base := s.DOIBase
	if base == "" {
		base = "https://doi.org"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+doi, nil)
	req.Header.Set("Accept", "application/x-bibtex; charset=utf-8")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return bib.Entry{}, errors.New("não foi possível consultar o DOI (sem internet?)")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return bib.Entry{}, errors.New("DOI não encontrado")
	}
	if resp.StatusCode != http.StatusOK {
		return bib.Entry{}, fmt.Errorf("consulta do DOI falhou (%s)", resp.Status)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	es := bib.Parse(string(body), "")
	if len(es) == 0 {
		return bib.Entry{}, errors.New("resposta do DOI sem dados BibTeX")
	}
	e := es[0]
	if e.Fields["doi"] == "" {
		e.Fields["doi"] = doi
	}
	return e, nil
}

// ---------- citação ----------

// CiteStyle são os comandos de citação adequados ao pacote do documento.
type CiteStyle struct {
	InText  string `json:"inText"` // Autor (ano)
	Paren   string `json:"paren"`  // (AUTOR, ano)
	Package string `json:"package"`
}

// CiteCommands detecta o estilo de citação pelo preâmbulo do principal (S08 CA4).
func (s *Service) CiteCommands(project string) (CiteStyle, error) {
	src, err := s.readMain(project)
	if err != nil {
		return CiteStyle{}, err
	}
	pk := latex.LoadedPackages(src)
	switch {
	case pk["abntex2cite"]:
		return CiteStyle{`\citeonline`, `\cite`, "abntex2cite"}, nil
	case pk["biblatex"]:
		return CiteStyle{`\textcite`, `\parencite`, "biblatex"}, nil
	case pk["natbib"]:
		return CiteStyle{`\citet`, `\citep`, "natbib"}, nil
	}
	return CiteStyle{`\cite`, `\cite`, ""}, nil
}

// ---------- rótulos e referências cruzadas ----------

// Label é um \label{} do projeto.
type Label struct {
	Key     string `json:"key"`
	Kind    string `json:"kind"` // figure | table | equation | chapter | section | other
	File    string `json:"file"`
	Line    int    `json:"line"`
	Context string `json:"context"` // legenda ou título próximo
}

var (
	labelRe   = regexp.MustCompile(`\\label\s*\{([^}]*)\}`)
	captionRe = regexp.MustCompile(`\\caption\s*(?:\[[^\]]*\])?\s*\{`)
	headRe    = regexp.MustCompile(`\\(chapter|section|subsection|subsubsection)\*?\s*(?:\[[^\]]*\])?\s*\{`)
	envRe     = regexp.MustCompile(`\\begin\s*\{(figure|table|equation|align|gather|multline|longtable)\*?\}`)
	citeRe    = regexp.MustCompile(`\\(?:cite|citeonline|citeauthor|citeyear|textcite|parencite|autocite|citet|citep|nocite)\*?\s*(?:\[[^\]]*\]\s*){0,2}\{([^}]*)\}`)
	refRe     = regexp.MustCompile(`\\(?:ref|eqref|autoref|pageref|cref|Cref)\s*\{([^}]*)\}`)
)

var prefixKind = map[string]string{
	"fig": "figure", "tab": "table", "tbl": "table", "eq": "equation", "eqn": "equation",
	"cap": "chapter", "chap": "chapter", "ch": "chapter", "sec": "section", "subsec": "section", "ssec": "section",
}

// Labels lista rótulos de todos os .tex com tipo e contexto (S08 CA5).
func (s *Service) Labels(project string) ([]Label, error) {
	files, err := s.filesByExt(project, ".tex")
	if err != nil {
		return nil, err
	}
	out := []Label{}
	for _, f := range files {
		src, err := s.ReadFile(project, f)
		if err != nil {
			continue
		}
		lines := strings.Split(src, "\n")
		for i, raw := range lines {
			for _, m := range labelRe.FindAllStringSubmatch(latex.StripComment(raw), -1) {
				l := Label{Key: strings.TrimSpace(m[1]), File: f, Line: i + 1}
				l.Kind, l.Context = labelInfo(l.Key, lines, i)
				out = append(out, l)
			}
		}
	}
	return out, nil
}

// labelInfo deduz tipo (prefixo ou ambiente) e contexto (legenda/título).
func labelInfo(key string, lines []string, at int) (kind, ctx string) {
	if p, _, ok := strings.Cut(key, ":"); ok {
		kind = prefixKind[strings.ToLower(p)]
	}
	from, to := max(0, at-8), min(len(lines)-1, at+8)
	for j := at; j >= from && (kind == "" || ctx == ""); j-- {
		line := latex.StripComment(lines[j])
		if m := envRe.FindStringSubmatch(line); m != nil && kind == "" {
			kind = map[string]string{"figure": "figure", "table": "table", "longtable": "table"}[m[1]]
			if kind == "" {
				kind = "equation"
			}
		}
		if loc := headRe.FindStringSubmatchIndex(line); loc != nil && j >= at-1 {
			if kind == "" {
				kind = map[string]string{"chapter": "chapter"}[line[loc[2]:loc[3]]]
				if kind == "" {
					kind = "section"
				}
			}
			if ctx == "" && (kind == "chapter" || kind == "section") {
				ctx = argAt(line, loc[1]-1)
			}
		}
	}
	if kind == "figure" || kind == "table" {
		for j := from; j <= to && ctx == ""; j++ {
			line := latex.StripComment(lines[j])
			if loc := captionRe.FindStringIndex(line); loc != nil {
				ctx = argAt(line, loc[1]-1)
			}
		}
	}
	if kind == "" {
		kind = "other"
	}
	return kind, ctx
}

func argAt(line string, open int) string {
	depth := 0
	for i := open; i < len(line); i++ {
		switch line[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return strings.TrimSpace(line[open+1 : i])
			}
		}
	}
	return strings.TrimSpace(line[open+1:])
}

// BuildCrossRef gera o texto de referência cruzada para um rótulo (ex.: Figura~\ref{fig:x}).
func (s *Service) BuildCrossRef(project, key string) (string, error) {
	labels, err := s.Labels(project)
	if err != nil {
		return "", err
	}
	kind := "other"
	for _, l := range labels {
		if l.Key == key {
			kind = l.Kind
		}
	}
	pt := true
	if src, err := s.readMain(project); err == nil {
		pt = latex.IsPortuguese(src)
	}
	words := map[string][2]string{ // pt, en
		"figure": {"Figura", "Figure"}, "table": {"Tabela", "Table"}, "equation": {"Equação", "Eq."},
		"chapter": {"Capítulo", "Chapter"}, "section": {"Seção", "Section"},
	}
	cmd := `\ref{` + key + `}`
	if kind == "equation" {
		cmd = `\eqref{` + key + `}`
	}
	w, ok := words[kind]
	if !ok {
		return cmd, nil
	}
	if pt {
		return w[0] + "~" + cmd, nil
	}
	return w[1] + "~" + cmd, nil
}

// ---------- avisos ----------

// RefWarning é citação ou referência sem destino (S08 CA8).
type RefWarning struct {
	Kind string `json:"kind"` // cite | ref
	Key  string `json:"key"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// CheckReferences acha \cite sem entrada no .bib e \ref sem \label.
func (s *Service) CheckReferences(project string) ([]RefWarning, error) {
	keys, err := s.existingKeys(project)
	if err != nil {
		return nil, err
	}
	labels, err := s.Labels(project)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, l := range labels {
		known[l.Key] = true
	}
	files, _ := s.filesByExt(project, ".tex")
	out := []RefWarning{}
	for _, f := range files {
		src, _ := s.ReadFile(project, f)
		for i, raw := range strings.Split(src, "\n") {
			line := latex.StripComment(raw)
			for _, m := range citeRe.FindAllStringSubmatch(line, -1) {
				for _, k := range strings.Split(m[1], ",") {
					if k = strings.TrimSpace(k); k != "" && k != "*" && !keys[k] {
						out = append(out, RefWarning{"cite", k, f, i + 1})
					}
				}
			}
			for _, m := range refRe.FindAllStringSubmatch(line, -1) {
				if k := strings.TrimSpace(m[1]); k != "" && !known[k] {
					out = append(out, RefWarning{"ref", k, f, i + 1})
				}
			}
		}
	}
	return out, nil
}
