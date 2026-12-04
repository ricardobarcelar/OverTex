// Package texdeps diz o que instalar quando falta algo ao LaTeX (S31): o
// pacote do TeX Live (TinyTeX/tlmgr) e o do Debian/Ubuntu (apt) que contém um
// arquivo (.sty, .cls, .ldf…) ou um programa (xelatex, biber…). A tabela vem
// do catálogo oficial do TeX Live (tools/texindex) e funciona sem internet.
package texdeps

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

//go:embed index.txt.gz
var indexGz []byte

// Dep: o que instalar.
type Dep struct {
	File    string `json:"file,omitempty"`    // arquivo LaTeX faltando
	Program string `json:"program,omitempty"` // ou programa faltando
	TL      string `json:"tl,omitempty"`      // pacote do TeX Live (tlmgr install)
	Debian  string `json:"debian,omitempty"`  // pacote do Debian/Ubuntu (apt install)
	Name    string `json:"name"`              // descrição para o usuário
}

var (
	once  sync.Once
	files map[string]int // arquivo → índice do pacote
	pkgs  []string       // pacotes do TeX Live
	pcoll []int          // pacote → índice da coleção
	colls []string       // coleções (sem "collection-")
)

func load() {
	files = map[string]int{}
	zr, err := gzip.NewReader(bytes.NewReader(indexGz))
	if err != nil {
		return
	}
	sc := bufio.NewScanner(zr)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "C "):
			colls = append(colls, l[2:])
		case strings.HasPrefix(l, "P "):
			name, idx, _ := strings.Cut(l[2:], " ")
			n, _ := strconv.Atoi(idx)
			pkgs, pcoll = append(pkgs, name), append(pcoll, n)
		default:
			name, idx, ok := strings.Cut(l, " ")
			if n, err := strconv.Atoi(idx); ok && err == nil {
				files[name] = n
			}
		}
	}
}

// debianColl: coleção do TeX Live → pacote do Debian, quando o nome não segue
// a regra "texlive-<coleção>" (lang* vira "texlive-lang-*").
var debianColl = map[string]string{
	"basic": "texlive-base", "latex": "texlive-latex-base", "latexrecommended": "texlive-latex-recommended",
	"latexextra": "texlive-latex-extra", "fontsrecommended": "texlive-fonts-recommended", "fontsextra": "texlive-fonts-extra",
	"fontutils": "texlive-font-utils", "binextra": "texlive-extra-utils", "mathscience": "texlive-science",
	"bibtexextra": "texlive-bibtex-extra", "formatsextra": "texlive-formats-extra", "plaingeneric": "texlive-plain-generic",
	"context": "context", "texworks": "", "wintools": "",
}

// debianPkg: pacotes do TeX Live que o Debian empacota à parte.
var debianPkg = map[string]string{"biber": "biber", "latexmk": "latexmk", "xindy": "xindy"}

func debianOf(tl, coll string) string {
	if d, ok := debianPkg[tl]; ok {
		return d
	}
	if d, ok := debianColl[coll]; ok {
		return d
	}
	if lang, ok := strings.CutPrefix(coll, "lang"); ok {
		return "texlive-lang-" + lang
	}
	return "texlive-" + coll
}

// File procura o pacote que contém o arquivo (ex.: "spanish.ldf").
func File(name string) (Dep, bool) {
	once.Do(load)
	i, ok := files[name]
	if !ok || i >= len(pkgs) {
		return Dep{}, false
	}
	tl, coll := pkgs[i], ""
	if c := pcoll[i]; c < len(colls) {
		coll = colls[c]
	}
	d := Dep{File: name, TL: tl, Debian: debianOf(tl, coll), Name: "pacote LaTeX " + tl}
	if lang, ok := strings.CutPrefix(tl, "babel-"); ok {
		d.Name = "idioma " + langName(lang)
	} else if lang, ok := strings.CutPrefix(tl, "hyphen-"); ok {
		d.Name = "hifenização do idioma " + langName(lang)
	}
	return d, true
}

// programs: programa → (pacote TeX Live, pacote Debian).
var programs = map[string][2]string{
	"pdflatex": {"pdftex", "texlive-latex-base"}, "xelatex": {"xetex", "texlive-xetex"},
	"lualatex": {"luatex", "texlive-luatex"}, "latexmk": {"latexmk", "latexmk"},
	"biber": {"biber", "biber"}, "bibtex": {"bibtex", "texlive-binaries"}, "bibtex8": {"bibtex8", "texlive-binaries"},
	"makeindex": {"makeindex", "texlive-binaries"}, "makeglossaries": {"glossaries", "texlive-latex-extra"},
	"xindy": {"xindy", "xindy"}, "latexdiff": {"latexdiff", "texlive-extra-utils"}, "synctex": {"synctex", "texlive-binaries"},
}

// Program devolve o pacote de um programa do LaTeX (ex.: "xelatex").
func Program(name string) (Dep, bool) {
	p, ok := programs[name]
	if !ok {
		return Dep{}, false
	}
	return Dep{Program: name, TL: p[0], Debian: p[1], Name: "programa " + name}, true
}

// langNames: nomes do babel → português.
var langNames = map[string]string{
	"spanish": "espanhol", "french": "francês", "german": "alemão", "italian": "italiano", "english": "inglês",
	"portuges": "português", "portuguese": "português", "latin": "latim", "greek": "grego", "russian": "russo",
	"dutch": "holandês", "catalan": "catalão", "galician": "galego", "polish": "polonês", "czech": "tcheco",
	"swedish": "sueco", "danish": "dinamarquês", "norsk": "norueguês", "finnish": "finlandês", "turkish": "turco",
	"japanese": "japonês", "chinese": "chinês", "korean": "coreano", "arabic": "árabe", "hebrew": "hebraico",
	"esperanto": "esperanto", "romanian": "romeno", "hungarian": "húngaro", "ukrainian": "ucraniano",
}

func langName(l string) string {
	if n, ok := langNames[l]; ok {
		return n
	}
	return l
}
