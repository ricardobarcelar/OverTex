package tools

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"overtex/internal/texdeps"
)

func noSystem(string) (string, error) { return "", errors.New("não") }

// fakeTinyTeX monta um .tar.xz com .TinyTeX/bin/x86_64-linux/{tlmgr,latexmk}.
// O tlmgr falso registra as chamadas em log e responde a "search".
func fakeTinyTeX(t *testing.T, log string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("teste do pacote Linux")
	}
	if _, err := exec.LookPath("xz"); err != nil {
		t.Skip("sem xz")
	}
	src := t.TempDir()
	bin := filepath.Join(src, ".TinyTeX", "bin", "x86_64-linux")
	os.MkdirAll(bin, 0o755)
	tl := "#!/bin/sh\necho \"$@\" >> " + log + "\nif [ \"$1\" = search ]; then printf 'tlmgr: package repository x (verified)\\nlipsum:\\n\\ttexmf-dist/tex/latex/lipsum/lipsum.sty\\n'; fi\n"
	os.WriteFile(filepath.Join(bin, "tlmgr"), []byte(tl), 0o755)
	os.WriteFile(filepath.Join(bin, "latexmk"), []byte("#!/bin/sh\n"), 0o755)
	out := filepath.Join(t.TempDir(), "TinyTeX-1-linux-x86_64.tar.xz")
	if b, err := exec.Command("tar", "-cJf", out, "-C", src, ".TinyTeX").CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
	return out
}

func TestS30_CA1_CA2_InstalaTinyTeX(t *testing.T) {
	log := filepath.Join(t.TempDir(), "tlmgr.log")
	pkg := fakeTinyTeX(t, log)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, pkg) }))
	defer srv.Close()

	m := New(t.TempDir())
	m.LookSystem = noSystem
	m.TinyTeXURL = srv.URL + "/TinyTeX-1-linux-x86_64.tar.xz"
	if st := m.Status(); st.TeX.State != Missing || st.TeX.Hint == "" || st.AutoPackages {
		t.Fatalf("%+v", st.TeX)
	}
	if err := m.RunSync(context.Background(), "tex", m.InstallTeX); err != nil {
		t.Fatal(err)
	}
	st := m.Status()
	if st.TeX.State != Managed || !st.AutoPackages || st.Installing != "" {
		t.Fatalf("%+v", st)
	}
	p, err := m.LookPath("latexmk")
	if err != nil || !strings.HasPrefix(p, m.Dir) {
		t.Errorf("%s %v", p, err)
	}
	b, _ := os.ReadFile(log)
	if !strings.Contains(string(b), "postaction install script xetex") || !strings.Contains(string(b), "install latexmk synctex abntex2") {
		t.Errorf("%s", b)
	}
	env := strings.Join(m.Env(), "\n")
	if !strings.Contains(env, filepath.Join(m.Dir, "TinyTeX", "bin", "x86_64-linux")+string(os.PathListSeparator)) {
		t.Error("PATH sem TinyTeX")
	}
	// CA3: pacote faltando
	got, err := m.InstallMissing(context.Background(), "lipsum.sty")
	if err != nil || got != "lipsum" {
		t.Fatalf("%q %v", got, err)
	}
	// S31: arquivo conhecido vem da tabela embutida (sem busca na internet)
	if b, _ := os.ReadFile(log); strings.Contains(string(b), "search") || !strings.HasSuffix(strings.TrimSpace(string(b)), "install lipsum") {
		t.Errorf("%s", b)
	}
	// arquivo fora da tabela: busca no repositório
	if got, err := m.InstallMissing(context.Background(), "zz-fora-da-tabela.sty"); err != nil || got != "lipsum" {
		t.Fatalf("%q %v", got, err)
	}
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "search --global --file /zz-fora-da-tabela.sty") {
		t.Errorf("%s", b)
	}
}

// S31 CA3: TeX Live do sistema → apt como administrador (janela de senha).
func TestS31_CA3_AptInstall(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("só Linux")
	}
	m := New(t.TempDir())
	m.LookSystem = func(n string) (string, error) {
		if n == "apt-get" || n == "pkexec" {
			return "/usr/bin/" + n, nil
		}
		return "", exec.ErrNotFound
	}
	log := filepath.Join(t.TempDir(), "elev.log")
	code := 0
	d := texdeps.Dep{TL: "babel-spanish", Debian: "texlive-lang-spanish", Name: "idioma espanhol"}
	m.Elevate = func(ctx context.Context, args ...string) *exec.Cmd {
		os.WriteFile(log, []byte(strings.Join(args, " ")), 0o644)
		return exec.CommandContext(ctx, "sh", "-c", "exit "+strconv.Itoa(code))
	}
	if err := m.InstallDep(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(log); string(b) != "apt-get install -y texlive-lang-spanish" {
		t.Errorf("%s", b)
	}
	code = 126 // janela de senha fechada
	if err := m.InstallDep(context.Background(), d); err == nil || !strings.Contains(err.Error(), "cancelada") {
		t.Errorf("%v", err)
	}
	m.LookSystem = func(string) (string, error) { return "", exec.ErrNotFound }
	if err := m.InstallDep(context.Background(), d); err == nil || !strings.Contains(err.Error(), "sudo apt install texlive-lang-spanish") {
		t.Errorf("%v", err)
	}
}

func TestS30_PackageFromSearch(t *testing.T) {
	cases := map[string]string{
		"tlmgr: package repository https://x (verified)\ntodonotes:\n\ttexmf-dist/tex/latex/todonotes/todonotes.sty\n": "todonotes",
		"biber.x86_64-linux:\n\tbin/x86_64-linux/biber\n":                                                              "biber",
		"tlmgr: package repository x\n":                                                                                "",
	}
	for in, want := range cases {
		if got := PackageFromSearch(in); got != want {
			t.Errorf("%q → %q", in, got)
		}
	}
}

func TestS30_InstalaPandoc(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("pacote linux-amd64")
	}
	var tgz bytes.Buffer
	gz := gzip.NewWriter(&tgz)
	tw := tar.NewWriter(gz)
	body := []byte("#!/bin/sh\necho pandoc 9\n")
	tw.WriteHeader(&tar.Header{Name: "pandoc-9/bin/pandoc", Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})
	tw.Write(body)
	tw.Close()
	gz.Close()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			fmt.Fprintf(w, `{"assets":[{"name":"pandoc-9-windows-x86_64.zip","browser_download_url":"x"},{"name":"pandoc-9-linux-amd64.tar.gz","browser_download_url":"%s/p.tgz"}]}`, srv.URL)
			return
		}
		w.Write(tgz.Bytes())
	}))
	defer srv.Close()
	m := New(t.TempDir())
	m.LookSystem = noSystem
	m.PandocAPI = srv.URL + "/latest"
	if m.Status().Pandoc.State != Missing {
		t.Fatal("pandoc devia faltar")
	}
	if err := m.RunSync(context.Background(), "pandoc", m.InstallPandoc); err != nil {
		t.Fatal(err)
	}
	if st := m.Status().Pandoc; st.State != Managed {
		t.Fatalf("%+v", st)
	}
}

func TestS30_Ocupado(t *testing.T) {
	m := New(t.TempDir())
	block := make(chan struct{})
	if err := m.Run("tex", func(context.Context) error { <-block; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := m.Run("pandoc", func(context.Context) error { return nil }); !errors.Is(err, ErrBusy) {
		t.Error(err)
	}
	close(block)
}
