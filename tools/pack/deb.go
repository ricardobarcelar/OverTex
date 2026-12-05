package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DebOptions do pacote .deb.
type DebOptions struct {
	Binary   string // binário desktop já compilado
	Version  string
	Arch     string // amd64, arm64
	Webkit41 bool   // binário ligado ao webkit2gtk-4.1
	OutDir   string
}

// Dependências: o apt instala o LaTeX e o resto junto com o OverTex.
var (
	debDepends = []string{
		"libgtk-3-0 | libgtk-3-0t64",
		"latexmk", "texlive-latex-extra", "texlive-xetex", "texlive-lang-portuguese",
		"texlive-publishers", "texlive-bibtex-extra", "texlive-extra-utils", "biber",
	}
	debRecommends = []string{"pandoc", "hunspell-pt-br", "texlive-lang-spanish", "texlive-fonts-recommended", "texlive-science"}
)

const desktopEntry = `[Desktop Entry]
Type=Application
Name=OverTex
GenericName=Editor LaTeX
Comment=Escreva teses, dissertações e artigos em LaTeX sem complicação
Exec=overtex
Icon=overtex
Terminal=false
StartupWMClass=overtex
Categories=Office;Publishing;Education;
Keywords=LaTeX;TeX;tese;dissertação;artigo;ABNT;abnTeX2;
`

const copyright = `Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/
Upstream-Name: OverTex

Files: *
Copyright: 2026 Ricardo Barcelar
License: PolyForm-Noncommercial-1.0.0
 Required Notice: Copyright (c) 2026 Ricardo Barcelar (https://github.com/ricardobarcelar/OverTex)
 .
 Uso, cópia e modificação permitidos só para fins não comerciais, mantendo
 este aviso. Termos completos: https://polyformproject.org/licenses/noncommercial/1.0.0

Files: abnt.csl (embutido)
License: CC-BY-SA-3.0
Comment: Estilo ABNT do Citation Style Language (github.com/citation-style-language/styles).
`

type debFile struct {
	path string // sem "/" inicial
	mode int64
	data []byte
}

// BuildDeb monta overtex_<versão>_<arch>.deb (ar + control.tar.gz + data.tar.gz).
func BuildDeb(o DebOptions) (string, error) {
	bin, err := os.ReadFile(o.Binary)
	if err != nil {
		return "", fmt.Errorf("binário não encontrado (rode make build): %w", err)
	}
	if o.Arch == "" {
		o.Arch = "amd64"
	}
	files := []debFile{
		{"usr/bin/overtex", 0o755, bin},
		{"usr/share/applications/overtex.desktop", 0o644, []byte(desktopEntry)},
		{"usr/share/doc/overtex/copyright", 0o644, []byte(copyright)},
	}
	for _, s := range []int{48, 64, 128, 256, 512} {
		files = append(files, debFile{fmt.Sprintf("usr/share/icons/hicolor/%dx%d/apps/overtex.png", s, s), 0o644, LogoPNG(s)})
	}
	files = append(files, debFile{"usr/share/pixmaps/overtex.png", 0o644, LogoPNG(128)})

	var size int64
	var sums strings.Builder
	for _, f := range files {
		size += int64(len(f.data))
		fmt.Fprintf(&sums, "%x  %s\n", md5.Sum(f.data), f.path)
	}
	deps := append([]string{}, debDepends...)
	if o.Webkit41 {
		deps = append([]string{"libwebkit2gtk-4.1-0"}, deps...)
	} else {
		deps = append([]string{"libwebkit2gtk-4.0-37"}, deps...)
	}
	control := fmt.Sprintf(`Package: overtex
Version: %s
Section: tex
Priority: optional
Architecture: %s
Maintainer: Ricardo Barcelar <overtex@users.noreply.invalid>
Homepage: https://github.com/ricardobarcelar/OverTex
Installed-Size: %d
Depends: %s
Recommends: %s
Description: editor LaTeX para quem não é TeXpert
 Escreva teses, dissertações e artigos em LaTeX como num editor comum:
 modo visual, tabelas, figuras, equações, citações ABNT (abnTeX2),
 explicação de erros em português, histórico de versões e PDF lado a lado.
`, o.Version, o.Arch, (size+1023)/1024, strings.Join(deps, ", "), strings.Join(debRecommends, ", "))

	ctrl, err := tarGz([]debFile{{"control", 0o644, []byte(control)}, {"md5sums", 0o644, []byte(sums.String())}})
	if err != nil {
		return "", err
	}
	data, err := tarGz(files)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(o.OutDir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(o.OutDir, fmt.Sprintf("overtex_%s_%s.deb", o.Version, o.Arch))
	var ar bytes.Buffer
	ar.WriteString("!<arch>\n")
	for _, m := range []struct {
		name string
		data []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", ctrl}, {"data.tar.gz", data}} {
		fmt.Fprintf(&ar, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", m.name, time.Now().Unix(), 0, 0, "100644", len(m.data))
		ar.Write(m.data)
		if len(m.data)%2 == 1 {
			ar.WriteByte('\n')
		}
	}
	return out, os.WriteFile(out, ar.Bytes(), 0o644)
}

// tarGz cria um tar.gz com os arquivos e as pastas intermediárias (./...).
func tarGz(files []debFile) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	now := time.Now()
	dirs := map[string]bool{}
	for _, f := range files {
		for d := path.Dir(f.path); d != "."; d = path.Dir(d) {
			dirs[d] = true
		}
	}
	var dl []string
	for d := range dirs {
		dl = append(dl, d)
	}
	sort.Strings(dl)
	for _, d := range dl {
		if err := tw.WriteHeader(&tar.Header{Name: "./" + d + "/", Mode: 0o755, Typeflag: tar.TypeDir, ModTime: now, Uname: "root", Gname: "root"}); err != nil {
			return nil, err
		}
	}
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{Name: "./" + f.path, Mode: f.mode, Size: int64(len(f.data)), Typeflag: tar.TypeReg, ModTime: now, Uname: "root", Gname: "root"}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
