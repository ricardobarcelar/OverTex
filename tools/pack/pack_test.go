package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"debug/pe"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// lê os membros de um arquivo ar (.deb).
func arMembers(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	if !bytes.HasPrefix(data, []byte("!<arch>\n")) {
		t.Fatal("não é ar")
	}
	out := map[string][]byte{}
	p := 8
	for p+60 <= len(data) {
		h := data[p : p+60]
		name := strings.TrimSpace(string(h[:16]))
		var size int
		for _, c := range strings.TrimSpace(string(h[48:58])) {
			size = size*10 + int(c-'0')
		}
		out[name] = data[p+60 : p+60+size]
		p += 60 + size + size%2
	}
	return out
}

func tarFiles(t *testing.T, tgz []byte) map[string][]byte {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(tr)
		out[h.Name] = b
	}
}

// S28 CA1: .deb com Depends e arquivos esperados.
func TestS28_CA1_Deb(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "overtex")
	os.WriteFile(bin, []byte("#!/bin/sh\necho overtex\n"), 0o755)
	deb, err := BuildDeb(DebOptions{Binary: bin, Version: "1.2.3", Arch: "amd64", Webkit41: true, OutDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(deb)
	m := arMembers(t, data)
	if string(m["debian-binary"]) != "2.0\n" {
		t.Fatal("debian-binary")
	}
	ctrl := string(tarFiles(t, m["control.tar.gz"])["./control"])
	for _, want := range []string{"Package: overtex", "Version: 1.2.3", "libwebkit2gtk-4.1-0", "texlive-xetex", "latexmk", "biber", "Recommends: pandoc"} {
		if !strings.Contains(ctrl, want) {
			t.Errorf("control sem %q:\n%s", want, ctrl)
		}
	}
	files := tarFiles(t, m["data.tar.gz"])
	for _, f := range []string{"./usr/bin/overtex", "./usr/share/applications/overtex.desktop", "./usr/share/icons/hicolor/256x256/apps/overtex.png"} {
		if _, ok := files[f]; !ok {
			t.Errorf("faltou %s", f)
		}
	}
	if dpkg, err := exec.LookPath("dpkg-deb"); err == nil {
		out, err := exec.Command(dpkg, "--info", deb).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "Depends: libwebkit2gtk-4.1-0") {
			t.Fatalf("dpkg-deb --info: %v\n%s", err, out)
		}
		out, err = exec.Command(dpkg, "--contents", deb).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "./usr/bin/overtex") {
			t.Fatalf("dpkg-deb --contents: %v\n%s", err, out)
		}
	}
}

// S28 CA2: OverTex.exe PE amd64, subsistema GUI, com ícone.
func TestS28_CA2_Windows(t *testing.T) {
	if testing.Short() {
		t.Skip("compila o app inteiro para Windows")
	}
	out := t.TempDir()
	made, err := BuildWindows(WinOptions{Version: "1.2.3", Arch: "amd64", OutDir: out, Root: "../.."})
	if err != nil {
		t.Fatal(err)
	}
	f, err := pe.Open(made[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	oh, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || oh.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI {
		t.Fatalf("PE inesperado: machine %x", f.Machine)
	}
	if f.Section(".rsrc") == nil {
		t.Fatal("sem recursos (ícone)")
	}
	if _, err := os.Stat(filepath.Join("..", "..", "rsrc_windows_amd64.syso")); err == nil {
		t.Fatal(".syso ficou na pasta")
	}
}

func TestLogoICO(t *testing.T) {
	ico := LogoICO(48, 16)
	if len(ico) < 100 || ico[2] != 1 || ico[4] != 2 {
		t.Fatal("ico inválido")
	}
}
