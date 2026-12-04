// Comando texindex gera internal/texdeps/index.txt.gz a partir do catálogo
// oficial do TeX Live (texlive.tlpdb, só dados): para cada arquivo LaTeX
// (.sty, .cls, .ldf…), o pacote do TeX Live e a coleção a que pertence. O
// OverTex usa a tabela, sem internet, para dizer o que instalar quando um
// arquivo falta (S31).
//
//	curl -LO https://mirror.ctan.org/systems/texlive/tlnet/tlpkg/texlive.tlpdb.xz
//	xz -d texlive.tlpdb.xz
//	go run ./tools/texindex texlive.tlpdb
package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
)

// exts: tipos de arquivo que o LaTeX procura e cujo "not found" vira instalação.
var exts = map[string]bool{
	".sty": true, ".cls": true, ".ldf": true, ".def": true, ".cfg": true, ".fd": true, ".clo": true,
	".bst": true, ".cbx": true, ".bbx": true, ".lbx": true, ".tex": true,
}

type pkg struct {
	name  string
	files []string
	deps  []string
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: texindex texlive.tlpdb")
		os.Exit(2)
	}
	pkgs, err := parse(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	out := "internal/texdeps/index.txt.gz"
	n, err := write(out, pkgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	fmt.Printf("%s: %d arquivos\n", out, n)
}

func parse(file string) ([]*pkg, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var all []*pkg
	var cur *pkg
	inRun := false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "name "):
			cur = &pkg{name: strings.TrimPrefix(l, "name ")}
			all = append(all, cur)
			inRun = false
		case cur == nil:
		case strings.HasPrefix(l, "depend "):
			cur.deps = append(cur.deps, strings.TrimPrefix(l, "depend "))
		case strings.HasPrefix(l, "runfiles "):
			inRun = true
		case strings.HasPrefix(l, " "):
			if inRun {
				p := strings.Fields(l)[0]
				if (strings.Contains(p, "/tex/") || strings.Contains(p, "/bibtex/")) && exts[path.Ext(p)] {
					cur.files = append(cur.files, path.Base(p))
				}
			}
		default:
			inRun = false
		}
	}
	return all, sc.Err()
}

// write grava: linhas "C coleção", "P pacote índice-da-coleção" e
// "arquivo índice-do-pacote" (ordenadas por arquivo; o 1º pacote vence).
func write(out string, all []*pkg) (int, error) {
	collOf := map[string]string{}
	var colls []string
	for _, p := range all {
		if !strings.HasPrefix(p.name, "collection-") {
			continue
		}
		colls = append(colls, p.name)
		for _, d := range p.deps {
			if _, ok := collOf[d]; !ok && !strings.HasPrefix(d, "collection-") {
				collOf[d] = p.name
			}
		}
	}
	sort.Strings(colls)
	ci := map[string]int{}
	var b strings.Builder
	for i, c := range colls {
		ci[c] = i
		fmt.Fprintf(&b, "C %s\n", strings.TrimPrefix(c, "collection-"))
	}
	var pkgs []*pkg
	for _, p := range all {
		if _, ok := collOf[p.name]; ok && len(p.files) > 0 {
			pkgs = append(pkgs, p)
		}
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].name < pkgs[j].name })
	fileTo := map[string]int{}
	for i, p := range pkgs {
		fmt.Fprintf(&b, "P %s %d\n", p.name, ci[collOf[p.name]])
		for _, f := range p.files {
			if _, ok := fileTo[f]; !ok {
				fileTo[f] = i
			}
		}
	}
	files := make([]string, 0, len(fileTo))
	for f := range fileTo {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		fmt.Fprintf(&b, "%s %d\n", f, fileTo[f])
	}
	if err := os.MkdirAll(path.Dir(out), 0o755); err != nil {
		return 0, err
	}
	o, err := os.Create(out)
	if err != nil {
		return 0, err
	}
	defer o.Close()
	zw, _ := gzip.NewWriterLevel(o, gzip.BestCompression)
	if _, err := zw.Write([]byte(b.String())); err != nil {
		return 0, err
	}
	return len(files), zw.Close()
}
