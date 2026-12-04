package tools

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"overtex/internal/texdeps"
)

// Packages: o que o OverTex usa além do TinyTeX-1 (o resto vem sob demanda).
var Packages = []string{
	"latexmk", "synctex", "abntex2", "memoir", "babel-portuges", "hyphen-portuguese", "babel-english",
	"biblatex", "biber", "biblatex-abnt", "csquotes", "booktabs", "multirow", "longtable", "float",
	"caption", "todonotes", "latexdiff", "lastpage", "enumitem", "textcase", "chngcntr", "microtype",
	"fontspec", "lm", "xcolor", "pgf", "tabularx", "amsmath", "amsfonts", "siunitx", "listings",
}

func tinyURL() string {
	base := "https://github.com/rstudio/tinytex-releases/releases/download/daily/"
	switch {
	case runtime.GOOS == "windows":
		return base + "TinyTeX-1-windows.exe"
	case runtime.GOARCH == "arm64":
		return base + "TinyTeX-1-linux-arm64.tar.xz"
	default:
		return base + "TinyTeX-1-linux-x86_64.tar.xz"
	}
}

// download baixa url para dst mostrando progresso em MB.
func (m *Manager) download(ctx context.Context, url, dst, label string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "OverTex")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("sem conexão para baixar %s: %w", label, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("falha ao baixar %s (HTTP %d)", label, resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	total := resp.ContentLength
	buf := make([]byte, 256<<10)
	var got int64
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				return err
			}
			got += int64(n)
			if total > 0 {
				m.setProgress("Baixando %s: %d de %d MB", label, got>>20, total>>20)
			} else {
				m.setProgress("Baixando %s: %d MB", label, got>>20)
			}
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

// InstallTeX baixa o TinyTeX para Dir/TinyTeX e instala os pacotes do OverTex.
func (m *Manager) InstallTeX(ctx context.Context) error {
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(m.Dir, "tinytex-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	url := m.TinyTeXURL
	if url == "" {
		url = tinyURL()
	}
	file := filepath.Join(tmp, filepath.Base(url))
	if err := m.download(ctx, url, file, "LaTeX (TinyTeX)"); err != nil {
		return err
	}
	m.setProgress("Descompactando…")
	var extracted string
	if strings.HasSuffix(file, ".exe") {
		// autoextraível (7-Zip): cria a pasta TinyTeX na pasta atual
		cmd := exec.CommandContext(ctx, file, "-y")
		cmd.Dir = tmp
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("falha ao descompactar o TinyTeX: %v %s", err, out)
		}
		extracted = filepath.Join(tmp, "TinyTeX")
	} else {
		cmd := exec.CommandContext(ctx, "tar", "-xf", file, "-C", tmp)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("falha ao descompactar o TinyTeX: %v %s", err, out)
		}
		extracted = filepath.Join(tmp, ".TinyTeX")
	}
	if _, err := os.Stat(extracted); err != nil {
		return errors.New("pacote do TinyTeX inesperado (pasta não encontrada)")
	}
	dst := filepath.Join(m.Dir, "TinyTeX")
	_ = os.RemoveAll(dst)
	if err := os.Rename(extracted, dst); err != nil {
		return err
	}
	m.setProgress("Configurando…")
	_ = m.tlmgr(ctx, "postaction", "install", "script", "xetex")
	m.setProgress("Instalando pacotes do OverTex (abnTeX2, português, bibliografia…)")
	if err := m.tlmgr(ctx, append([]string{"install"}, Packages...)...); err != nil {
		return fmt.Errorf("LaTeX instalado, mas faltou instalar pacotes: %w", err)
	}
	return nil
}

func (m *Manager) tlmgr(ctx context.Context, args ...string) error {
	bin := m.texBinDir()
	if bin == "" {
		return errors.New("TinyTeX não instalado")
	}
	cmd, err := m.Command(ctx, "tlmgr", args...)
	if err != nil {
		return err
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("tlmgr %s: %v\n%s", strings.Join(args, " "), err, tail(string(out), 800))
	}
	return nil
}

func tail(s string, n int) string {
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}

// InstallLatexdiff: com TinyTeX, via tlmgr; no TeX Live do sistema, pelo apt.
func (m *Manager) InstallLatexdiff(ctx context.Context) error {
	if !m.TinyTeX() {
		return m.AptInstall(ctx, "texlive-extra-utils")
	}
	m.setProgress("Instalando latexdiff…")
	return m.tlmgr(ctx, "install", "latexdiff")
}

var tlmgrPkgRe = regexp.MustCompile(`(?m)^([A-Za-z0-9_.-]+?)(?:\.[a-z0-9_-]+)?:\s*$`)

// InstallMissing instala (TinyTeX) o pacote que contém file (ex.: "lipsum.sty").
// Devolve o nome do pacote instalado.
func (m *Manager) InstallMissing(ctx context.Context, file string) (string, error) {
	if !m.TinyTeX() {
		return "", errors.New("instalação automática só com o LaTeX do OverTex")
	}
	if d, ok := texdeps.File(file); ok { // tabela embutida: sem busca na internet
		m.setProgress("Baixando %s…", d.Name)
		return d.TL, m.tlmgr(ctx, "install", d.TL)
	}
	cmd, err := m.Command(ctx, "tlmgr", "search", "--global", "--file", "/"+file)
	if err != nil {
		return "", err
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("tlmgr search: %v", err)
	}
	pkg := PackageFromSearch(string(out))
	if pkg == "" {
		return "", fmt.Errorf("nenhum pacote do LaTeX contém %s", file)
	}
	return pkg, m.tlmgr(ctx, "install", pkg)
}

// PackageFromSearch lê a saída de "tlmgr search --global --file": o 1º
// cabeçalho "pacote:" (sem sufixo de plataforma).
func PackageFromSearch(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "tlmgr:") || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		if m := tlmgrPkgRe.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
			return m[1]
		}
	}
	return ""
}

// InstallPandoc baixa o pandoc oficial para Dir/bin.
func (m *Manager) InstallPandoc(ctx context.Context) error {
	m.setProgress("Procurando a versão mais recente do pandoc…")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.PandocAPI, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "OverTex")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("sem conexão: %w", err)
	}
	defer resp.Body.Close()
	var rel struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return fmt.Errorf("resposta inesperada do GitHub: %w", err)
	}
	want := map[string]string{"linux/amd64": "-linux-amd64.tar.gz", "linux/arm64": "-linux-arm64.tar.gz", "windows/amd64": "-windows-x86_64.zip"}[runtime.GOOS+"/"+runtime.GOARCH]
	url := ""
	for _, a := range rel.Assets {
		if want != "" && strings.HasSuffix(a.Name, want) {
			url = a.URL
		}
	}
	if url == "" {
		return errors.New("não há pandoc pronto para este sistema")
	}
	tmp, err := os.MkdirTemp("", "pandoc-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, filepath.Base(url))
	if err := m.download(ctx, url, file, "pandoc"); err != nil {
		return err
	}
	bin := filepath.Join(m.Dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	m.setProgress("Descompactando pandoc…")
	if strings.HasSuffix(file, ".zip") {
		return extractZipFile(file, "pandoc.exe", filepath.Join(bin, "pandoc.exe"))
	}
	return extractTarGzFile(file, "bin/pandoc", filepath.Join(bin, "pandoc"))
}

// extractZipFile copia do zip o arquivo cujo caminho termina em suffix.
func extractZipFile(zipPath, suffix, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "/"+suffix) || f.Name == suffix {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			return writeExec(rc, dst)
		}
	}
	return fmt.Errorf("%s não encontrado no pacote", suffix)
}

func extractTarGzFile(path, suffix, dst string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("%s não encontrado no pacote", suffix)
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg && strings.HasSuffix(h.Name, "/"+suffix) {
			return writeExec(tr, dst)
		}
	}
}

func writeExec(r io.Reader, dst string) error {
	tmp := dst + ".part"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// CanApt: Linux com apt e janela de senha (pkexec) — o OverTex instala
// pacotes do sistema sem o usuário abrir o terminal (S31).
func (m *Manager) CanApt() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	_, e1 := m.LookSystem("apt-get")
	_, e2 := m.LookSystem("pkexec")
	return e1 == nil && e2 == nil
}

func (m *Manager) elevate(ctx context.Context, args ...string) *exec.Cmd {
	if m.Elevate != nil {
		return m.Elevate(ctx, args...)
	}
	return exec.CommandContext(ctx, "pkexec", args...)
}

// AptInstall instala pacotes do Debian/Ubuntu como administrador (a senha é
// pedida numa janela do sistema). Lista de pacotes velha → atualiza e tenta de novo.
func (m *Manager) AptInstall(ctx context.Context, pkgs ...string) error {
	if !m.CanApt() {
		return fmt.Errorf("instale pelo terminal: sudo apt install %s", strings.Join(pkgs, " "))
	}
	m.setProgress("Instalando %s… (o sistema vai pedir sua senha)", strings.Join(pkgs, " "))
	out, err := m.elevate(ctx, append([]string{"apt-get", "install", "-y"}, pkgs...)...).CombinedOutput()
	if err != nil && (strings.Contains(string(out), "Unable to locate package") || strings.Contains(string(out), "404")) {
		m.setProgress("Atualizando a lista de pacotes… (o sistema pode pedir a senha de novo)")
		script := `apt-get update -qq && apt-get install -y "$@"`
		out, err = m.elevate(ctx, append([]string{"/bin/sh", "-c", script, "sh"}, pkgs...)...).CombinedOutput()
	}
	if err == nil {
		return nil
	}
	var ee *exec.ExitError
	o := string(out)
	switch {
	case errors.As(err, &ee) && (ee.ExitCode() == 126 || ee.ExitCode() == 127):
		return errors.New("instalação cancelada: a senha não foi confirmada")
	case strings.Contains(o, "Could not get lock"), strings.Contains(o, "dpkg frontend lock"):
		return errors.New("o sistema está instalando atualizações agora; tente de novo em alguns minutos")
	}
	return fmt.Errorf("apt: %v\n%s", err, tail(o, 600))
}

// InstallDep instala o que falta ao LaTeX: com TinyTeX pelo tlmgr, no TeX
// Live do sistema pelo apt (S31).
func (m *Manager) InstallDep(ctx context.Context, d texdeps.Dep) error {
	if m.TinyTeX() && d.TL != "" {
		m.setProgress("Baixando %s…", d.Name)
		return m.tlmgr(ctx, "install", d.TL)
	}
	if d.Debian == "" {
		return fmt.Errorf("não sei como instalar %s", d.Name)
	}
	return m.AptInstall(ctx, d.Debian)
}
