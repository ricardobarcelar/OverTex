package core

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"overtex/internal/latex"
)

// UploadFile é um arquivo enviado pela interface. Name pode conter caminho
// relativo (envio de pasta). Data chega em base64 no JSON.
type UploadFile struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
}

const (
	maxUploadBytes = 200 << 20
	maxUploadFiles = 5000
)

var errUnsafePath = errors.New("o template contém caminhos inválidos (../ ou absolutos)")

// collectUpload transforma os arquivos enviados (zip, .tex, pasta) em
// caminho relativo → conteúdo, já normalizado e validado.
func collectUpload(files []UploadFile) (map[string][]byte, error) {
	out := map[string][]byte{}
	total := 0
	add := func(name string, data []byte) error {
		rel, skip, err := cleanUploadPath(name)
		if err != nil {
			return err
		}
		if skip {
			return nil
		}
		total += len(data)
		if total > maxUploadBytes || len(out) >= maxUploadFiles {
			return errors.New("template grande demais (limite 200 MB / 5000 arquivos)")
		}
		out[rel] = toUTF8(rel, data)
		return nil
	}
	for _, f := range files {
		if strings.EqualFold(path.Ext(f.Name), ".zip") {
			zr, err := zip.NewReader(bytes.NewReader(f.Data), int64(len(f.Data)))
			if err != nil {
				return nil, fmt.Errorf("não foi possível abrir %q: zip inválido", f.Name)
			}
			for _, zf := range zr.File {
				if zf.FileInfo().IsDir() {
					continue
				}
				if zf.UncompressedSize64 > maxUploadBytes {
					return nil, errors.New("template grande demais (limite 200 MB)")
				}
				rc, err := zf.Open()
				if err != nil {
					return nil, err
				}
				data, err := io.ReadAll(io.LimitReader(rc, maxUploadBytes+1))
				rc.Close()
				if err != nil {
					return nil, err
				}
				if err := add(zf.Name, data); err != nil {
					return nil, err
				}
			}
			continue
		}
		if err := add(f.Name, f.Data); err != nil {
			return nil, err
		}
	}
	return stripCommonRoot(out), nil
}

// cleanUploadPath normaliza; skip=true p/ lixo de sistema (__MACOSX, .DS_Store).
func cleanUploadPath(name string) (rel string, skip bool, err error) {
	name = strings.ReplaceAll(name, `\`, "/")
	if strings.HasPrefix(name, "/") || (len(name) > 1 && name[1] == ':') {
		return "", false, errUnsafePath
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", false, errUnsafePath
		}
		if part == "__MACOSX" || part == ".DS_Store" || part == metaFile || part == ".git" {
			return "", true, nil
		}
	}
	if generatedFile(name) {
		return "", true, nil
	}
	rel = path.Clean(name)
	if rel == "." || rel == "" {
		return "", true, nil
	}
	return rel, false, nil
}

// stripCommonRoot remove a pasta raiz única (ex.: "modelo-sbc/main.tex" → "main.tex").
func stripCommonRoot(files map[string][]byte) map[string][]byte {
	root := ""
	for rel := range files {
		first, _, ok := strings.Cut(rel, "/")
		if !ok || (root != "" && first != root) {
			return files
		}
		root = first
	}
	if root == "" {
		return files
	}
	out := make(map[string][]byte, len(files))
	for rel, data := range files {
		out[strings.TrimPrefix(rel, root+"/")] = data
	}
	return out
}

var (
	docclassRe  = regexp.MustCompile(`\\documentclass\b`)
	beginDocRe  = regexp.MustCompile(`\\begin\s*\{document\}`)
	typicalMain = regexp.MustCompile(`(?i)(template|modelo|main|paper|thesis|tese|dissertac|article|artigo|sample|exemplo|manuscript)`)
)

// isMainTex: tem \documentclass e \begin{document} fora de comentários.
func isMainTex(src []byte) bool {
	var b strings.Builder
	for _, l := range strings.Split(string(src), "\n") {
		b.WriteString(latex.StripComment(l))
		b.WriteByte('\n')
	}
	s := b.String()
	return docclassRe.MatchString(s) && beginDocRe.MatchString(s)
}

// detectMain escolhe o arquivo principal entre os .tex do template.
func detectMain(files map[string][]byte) (string, error) {
	var cands []string
	for rel, data := range files {
		if strings.EqualFold(path.Ext(rel), ".tex") && isMainTex(data) {
			cands = append(cands, rel)
		}
	}
	if len(cands) == 0 {
		return "", errors.New("nenhum arquivo .tex principal (com \\documentclass e \\begin{document}) foi encontrado no template")
	}
	score := func(rel string) int {
		s := strings.Count(rel, "/") * 10
		switch base := strings.ToLower(path.Base(rel)); {
		case base == "main.tex":
			s -= 100
		case typicalMain.MatchString(base):
			s -= 50
		}
		return s
	}
	sort.Slice(cands, func(i, j int) bool {
		si, sj := score(cands[i]), score(cands[j])
		if si != sj {
			return si < sj
		}
		return cands[i] < cands[j]
	})
	return cands[0], nil
}

// generatedExt: arquivos que a compilação recria (não fazem parte do template).
var generatedExt = []string{".aux", ".log", ".dvi", ".blg", ".fls", ".fdb_latexmk", ".synctex.gz",
	".out", ".toc", ".lof", ".lot", ".bcf", ".run.xml", ".xdv", ".nav", ".snm", ".idx", ".ilg", ".ind"}

func generatedFile(name string) bool {
	low := strings.ToLower(name)
	for _, e := range generatedExt {
		if strings.HasSuffix(low, e) {
			return true
		}
	}
	return false
}

// cp1252 cobre 0x80–0x9F do Windows-1252 (aspas curvas, travessão…); o resto
// do Latin-1 coincide com Unicode.
var cp1252 = [32]rune{
	'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8d, 'Ž', 0x8f,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9d, 'ž', 'Ÿ',
}

var inputencLatinRe = regexp.MustCompile(`(\\usepackage\s*\[)\s*(?:latin1|latin9|ansinew|cp1252)\s*(\]\s*\{inputenc\})`)

// toUTF8 converte .tex/.bib em Latin-1/Windows-1252 para UTF-8 (o editor
// trabalha em UTF-8) e ajusta \usepackage[latin1]{inputenc} (S14 CA2).
func toUTF8(rel string, data []byte) []byte {
	ext := strings.ToLower(path.Ext(rel))
	if (ext != ".tex" && ext != ".bib") || utf8.Valid(data) {
		return data
	}
	var b strings.Builder
	b.Grow(len(data) + len(data)/8)
	for _, c := range data {
		if c >= 0x80 && c < 0xa0 {
			b.WriteRune(cp1252[c-0x80])
		} else {
			b.WriteRune(rune(c))
		}
	}
	out := b.String()
	if ext == ".tex" {
		out = inputencLatinRe.ReplaceAllString(out, "${1}utf8${2}")
	}
	return []byte(out)
}
