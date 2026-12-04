// Package tools cuida das ferramentas externas que o OverTex usa (S30):
// LaTeX (TeX Live do sistema ou TinyTeX instalado pelo próprio OverTex),
// pandoc, latexdiff e synctex. O PATH das ferramentas do OverTex vale só
// para os processos que o OverTex roda.
package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// State de uma ferramenta.
const (
	System  = "system"  // no PATH do sistema
	Managed = "managed" // instalada pelo OverTex
	Missing = "missing"
)

// Tool descreve uma ferramenta.
type Tool struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Path  string `json:"path,omitempty"`
	// Hint: como instalar quando falta e o OverTex não instala sozinho.
	Hint string `json:"hint,omitempty"`
}

// Status de todas as ferramentas + instalação em andamento.
type Status struct {
	TeX        Tool   `json:"tex"`
	Pandoc     Tool   `json:"pandoc"`
	Latexdiff  Tool   `json:"latexdiff"`
	Synctex    Tool   `json:"synctex"`
	Installing string `json:"installing,omitempty"` // "tex" | "pandoc" | "latexdiff" | "dep"
	Progress   string `json:"progress,omitempty"`
	Error      string `json:"error,omitempty"`
	// TinyTeX: pacotes faltando são instalados sozinhos na compilação.
	AutoPackages bool `json:"autoPackages"`
	// CanApt: instala pacotes do sistema pedindo a senha numa janela (S31).
	CanApt bool `json:"canApt"`
}

// Manager guarda a pasta de dados e o estado das instalações.
type Manager struct {
	Dir string
	// URLs trocáveis nos testes.
	TinyTeXURL string // vazio = release diária oficial
	PandocAPI  string // API de releases do pandoc
	// LookSystem procura no PATH do sistema (testes trocam).
	LookSystem func(string) (string, error)
	// Elevate monta um comando que roda como administrador, pedindo a senha
	// numa janela do sistema (Linux: pkexec). Testes trocam.
	Elevate func(ctx context.Context, args ...string) *exec.Cmd

	mu       sync.Mutex
	busy     string
	progress string
	lastErr  string
}

// New cria o gerenciador; dir "" usa DefaultDir().
func New(dir string) *Manager {
	if dir == "" {
		dir = DefaultDir()
	}
	return &Manager{Dir: dir, PandocAPI: "https://api.github.com/repos/jgm/pandoc/releases/latest", LookSystem: exec.LookPath}
}

// DefaultDir: OVERTEX_DATA, senão pasta de dados do usuário.
func DefaultDir() string {
	if d := os.Getenv("OVERTEX_DATA"); d != "" {
		return d
	}
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "OverTex")
		}
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "overtex")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "overtex")
}

func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// texBinDir: bin do TinyTeX instalado pelo OverTex ("" se não há).
func (m *Manager) texBinDir() string {
	root := filepath.Join(m.Dir, "TinyTeX", "bin")
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if e.IsDir() {
			return filepath.Join(root, e.Name())
		}
	}
	return ""
}

// binDirs: pastas de executáveis do OverTex (TinyTeX primeiro).
func (m *Manager) binDirs() []string {
	var out []string
	if d := m.texBinDir(); d != "" {
		out = append(out, d)
	}
	return append(out, filepath.Join(m.Dir, "bin"))
}

// TinyTeX diz se o LaTeX do OverTex está instalado.
func (m *Manager) TinyTeX() bool { return m.texBinDir() != "" }

// LookPath acha um executável: ferramentas do OverTex primeiro, depois o sistema.
func (m *Manager) LookPath(name string) (string, error) {
	p, _, err := m.look(name)
	return p, err
}

func (m *Manager) look(name string) (string, string, error) {
	for _, d := range m.binDirs() {
		for _, n := range candidates(name) {
			p := filepath.Join(d, n)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, Managed, nil
			}
		}
	}
	p, err := m.LookSystem(name)
	if err != nil {
		return "", Missing, err
	}
	return p, System, nil
}

func candidates(name string) []string {
	if runtime.GOOS == "windows" {
		return []string{name + ".exe", name + ".bat", name + ".cmd"}
	}
	return []string{name}
}

// Env devolve o ambiente com as pastas do OverTex no início do PATH.
func (m *Manager) Env() []string {
	env := os.Environ()
	extra := strings.Join(m.binDirs(), string(os.PathListSeparator))
	for i, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok && strings.EqualFold(k, "PATH") {
			env[i] = k + "=" + extra + string(os.PathListSeparator) + v
			return env
		}
	}
	return append(env, "PATH="+extra)
}

// Command cria um processo com o PATH do OverTex.
func (m *Manager) Command(ctx context.Context, name string, args ...string) (*exec.Cmd, error) {
	p, err := m.LookPath(name)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, p, args...)
	cmd.Env = m.Env()
	return cmd, nil
}

// Status atual.
func (m *Manager) Status() Status {
	tool := func(name, bin, hint string) Tool {
		p, st, _ := m.look(bin)
		t := Tool{Name: name, State: st, Path: p}
		if st == Missing {
			t.Hint = hint
		}
		return t
	}
	aptTeX := "Linux: sudo apt install texlive-latex-extra texlive-xetex texlive-lang-portuguese texlive-publishers latexmk biber — ou clique em Instalar (TinyTeX, sem senha)."
	diffHint := "Linux: sudo apt install texlive-extra-utils"
	if m.TinyTeX() || m.CanApt() {
		diffHint = ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{
		TeX:          tool("LaTeX", "latexmk", aptTeX),
		Pandoc:       tool("Pandoc (exportar Word)", "pandoc", ""),
		Latexdiff:    tool("latexdiff (PDF com diferenças)", "latexdiff", diffHint),
		Synctex:      tool("SyncTeX (PDF ↔ texto)", "synctex", "Vem com o LaTeX."),
		Installing:   m.busy,
		Progress:     m.progress,
		Error:        m.lastErr,
		AutoPackages: m.TinyTeX(),
		CanApt:       m.CanApt(),
	}
}

// ErrBusy: já há uma instalação em andamento.
var ErrBusy = errors.New("já há uma instalação em andamento")

// start marca uma instalação; o chamador roda run (em goroutine ou não).
func (m *Manager) start(what string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.busy != "" {
		return ErrBusy
	}
	m.busy, m.progress, m.lastErr = what, "Começando…", ""
	return nil
}

func (m *Manager) setProgress(format string, a ...any) {
	m.mu.Lock()
	m.progress = fmt.Sprintf(format, a...)
	m.mu.Unlock()
}

func (m *Manager) finish(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.busy, m.progress = "", ""
	if err != nil {
		m.lastErr = err.Error()
	}
}

// Run executa uma instalação em segundo plano (Status mostra o progresso).
func (m *Manager) Run(what string, f func(context.Context) error) error {
	if err := m.start(what); err != nil {
		return err
	}
	go func() { m.finish(f(context.Background())) }()
	return nil
}

// RunSync executa uma instalação e espera (testes, linha de comando).
func (m *Manager) RunSync(ctx context.Context, what string, f func(context.Context) error) error {
	if err := m.start(what); err != nil {
		return err
	}
	err := f(ctx)
	m.finish(err)
	return err
}
