// vendorjs gera frontend/vendor/ sem npm: baixa os pacotes fixados em
// packages.txt direto do registro npm e empacota com esbuild (Go).
// Uso: go run ./tools/vendorjs   (a partir da raiz do repositório)
package main

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

const (
	registry = "https://registry.npmjs.org"
	outDir   = "frontend/vendor"
	toolDir  = "tools/vendorjs"
)

func main() {
	pkgs, err := readPackages(filepath.Join(toolDir, "packages.txt"))
	check(err)
	tmp, err := os.MkdirTemp("", "overtex-vendor-")
	check(err)
	defer os.RemoveAll(tmp)
	nm := filepath.Join(tmp, "node_modules")

	for _, p := range pkgs {
		fmt.Println("baixando", p.name+"@"+p.version)
		check(fetch(p, filepath.Join(nm, filepath.FromSlash(p.name))))
	}

	check(os.RemoveAll(outDir))
	check(os.MkdirAll(filepath.Join(outDir, "licenses"), 0o755))

	for _, entry := range []string{"codemirror", "lucide", "prosemirror"} {
		res := api.Build(api.BuildOptions{
			EntryPoints:       []string{filepath.Join(toolDir, "entries", entry+".js")},
			Outfile:           filepath.Join(outDir, entry+".js"),
			Bundle:            true,
			Format:            api.FormatESModule,
			Target:            api.ES2020,
			MinifySyntax:      true,
			MinifyWhitespace:  true,
			MinifyIdentifiers: true,
			NodePaths:         []string{nm},
			LegalComments:     api.LegalCommentsEndOfFile,
			Write:             true,
			LogLevel:          api.LogLevelWarning,
		})
		if len(res.Errors) > 0 {
			log.Fatalf("esbuild %s: %v", entry, res.Errors[0].Text)
		}
	}

	// pdf.js: build "legacy" (compatível com WebKitGTK mais antigo).
	// Renomeado p/ .js: alguns servidores não conhecem o MIME de .mjs.
	for _, f := range []string{"pdf.min", "pdf.worker.min"} {
		check(copyFile(filepath.Join(nm, "pdfjs-dist", "legacy", "build", f+".mjs"), filepath.Join(outDir, f+".js")))
	}

	// KaTeX (pré-visualização de equações, S07): módulo + CSS + fontes woff2
	kd := filepath.Join(nm, "katex", "dist")
	check(copyFile(filepath.Join(kd, "katex.mjs"), filepath.Join(outDir, "katex.js")))
	check(os.MkdirAll(filepath.Join(outDir, "katex", "fonts"), 0o755))
	check(copyFile(filepath.Join(kd, "katex.min.css"), filepath.Join(outDir, "katex", "katex.min.css")))
	fonts, err := filepath.Glob(filepath.Join(kd, "fonts", "*.woff2"))
	check(err)
	for _, f := range fonts {
		check(copyFile(f, filepath.Join(outDir, "katex", "fonts", filepath.Base(f))))
	}

	for _, p := range pkgs {
		for _, lic := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt"} {
			src := filepath.Join(nm, filepath.FromSlash(p.name), lic)
			if _, err := os.Stat(src); err == nil {
				check(copyFile(src, filepath.Join(outDir, "licenses", strings.ReplaceAll(p.name, "/", "__")+".txt")))
				break
			}
		}
	}
	fmt.Println("ok →", outDir)
}

type pkg struct{ name, version string }

func readPackages(file string) ([]pkg, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []pkg
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndex(line, "@")
		if i <= 0 {
			return nil, fmt.Errorf("linha inválida: %q", line)
		}
		out = append(out, pkg{line[:i], line[i+1:]})
	}
	return out, sc.Err()
}

// fetch baixa o tarball do pacote e extrai em dest (removendo o prefixo "package/").
func fetch(p pkg, dest string) error {
	url := fmt.Sprintf("%s/%s/-/%s-%s.tgz", registry, p.name, path.Base(p.name), p.version)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, rel, ok := strings.Cut(h.Name, "/") // remove "package/"
		if !ok || strings.Contains(rel, "..") {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		f, err := os.Create(target)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, tr)
		f.Close()
		if err != nil {
			return err
		}
	}
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
