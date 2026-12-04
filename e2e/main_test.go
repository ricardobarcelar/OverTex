//go:build e2e

// Testes de interface (Playwright via playwright-go). Rodar: make e2e.
// Sobem o backend real + interface do disco numa porta local (D-006, D-010).
package e2e

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pw "github.com/mxschmitt/playwright-go"

	"overtex/internal/assist"
	"overtex/internal/core"
	"overtex/internal/server"
	"overtex/internal/testkit"
	"overtex/internal/tools"
)

var (
	browser pw.Browser
	baseURL string
	zips    = map[string]string{} // template de teste → caminho do .zip
	aiCalls atomic.Int32          // chamadas à API de IA falsa (S13)
	tmpDir  string
	expect  = pw.NewPlaywrightAssertions(5000)
	seq     atomic.Int64
	// S31: comandos "como administrador" (apt) ficam só registrados
	elevated   []string
	elevatedMu sync.Mutex
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	root, err := os.MkdirTemp("", "overtex-e2e-")
	must(err)
	defer os.RemoveAll(root)
	tmpDir, err = os.MkdirTemp("", "overtex-e2e-up-")
	must(err)
	defer os.RemoveAll(tmpDir)
	for _, tpl := range []string{"abntex2", "artigo", "relatorio"} {
		data, err := testkit.ZipDir(testkit.TemplateDir(tpl), "modelo-"+tpl+"/", nil)
		must(err)
		zips[tpl] = filepath.Join(tmpDir, tpl+".zip")
		must(os.WriteFile(zips[tpl], data, 0o644))
	}
	svc, err := core.New(root)
	must(err)
	// resolvedor de DOI falso (S08 CA7): sem internet nos testes
	doi := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/10.1234/teste" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`@article{Silva_2020, title={Aprendizado de Máquina na Prática}, author={Silva, Ana and Costa, Bruno}, journal={Revista Teste}, year={2020}, volume={3}}`))
	}))
	defer doi.Close()
	svc.DOIBase = doi.URL
	// API de IA falsa (S13): conta chamadas; nada sai da máquina nos testes
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		aiCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[{"type":"text","text":"Use \\textbf{texto} para negrito."}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
	}))
	defer ai.Close()
	svc.Assist = assist.New(filepath.Join(tmpDir, "config"))
	svc.Assist.BaseURL = ai.URL
	// ferramentas do OverTex numa pasta temporária (S30); LaTeX do sistema continua valendo
	svc.Tools = tools.New(filepath.Join(tmpDir, "data"))
	svc.Tools.LookSystem = func(name string) (string, error) {
		if name == "apt-get" || name == "pkexec" {
			return "/usr/bin/" + name, nil
		}
		return exec.LookPath(name)
	}
	svc.Tools.Elevate = func(ctx context.Context, args ...string) *exec.Cmd {
		elevatedMu.Lock()
		elevated = append(elevated, strings.Join(args, " "))
		elevatedMu.Unlock()
		return exec.CommandContext(ctx, "sleep", "1")
	}
	srv := httptest.NewServer(server.New(svc, os.DirFS("../frontend")))
	defer srv.Close()
	baseURL = srv.URL

	// baixa driver + Chromium na 1ª vez (cache em ~/.cache), sem npm
	must(pw.Install(&pw.RunOptions{Browsers: []string{"chromium"}, OnlyInstallShell: true, Verbose: false}))
	p, err := pw.Run()
	must(err)
	defer p.Stop()
	browser, err = p.Chromium.Launch()
	must(err)
	defer browser.Close()
	return m.Run()
}

// newPage abre aba nova com localStorage limpo (autocompilação desligada).
func newPage(t *testing.T) pw.Page {
	t.Helper()
	ctx, err := browser.NewContext(pw.BrowserNewContextOptions{
		BaseURL:  pw.String(baseURL),
		Viewport: &pw.Size{Width: 1440, Height: 900},
	})
	must(err)
	t.Cleanup(func() { ctx.Close() })
	must(ctx.AddInitScript(pw.Script{Content: pw.String(
		`if (!sessionStorage.getItem('init')) { sessionStorage.setItem('init','1'); localStorage.setItem('overtex.autocompile','0') }`)}))
	page, err := ctx.NewPage()
	must(err)
	return page
}

// createProject envia o .zip do template de teste pela UI e espera o projeto.
func createProject(t *testing.T, page pw.Page, template string) string {
	t.Helper()
	return uploadProject(t, page, zips[template])
}

// uploadProject envia arquivos (ou pasta) pela tela inicial e abre o projeto.
func uploadProject(t *testing.T, page pw.Page, paths ...string) string {
	t.Helper()
	name := uniqueName()
	openNewProject(t, page)
	ok(t, page.GetByTestId("template-file").SetInputFiles(paths))
	ok(t, page.GetByTestId("project-name").Fill(name))
	ok(t, page.GetByTestId("create-project").Click())
	ok(t, expect.Locator(page.GetByTestId("project-view")).ToBeVisible())
	ok(t, expect.Locator(page.GetByTestId("project-title")).ToHaveText(name))
	return name
}

func openNewProject(t *testing.T, page pw.Page) {
	t.Helper()
	ok(t, goTo(page, "/"))
	ok(t, expect.Locator(page.GetByTestId("new-project")).ToBeVisible())
	if vis, _ := page.GetByTestId("new-project-form").IsVisible(); !vis {
		ok(t, page.GetByTestId("new-project").Click())
	}
}

func uniqueName() string {
	return fmt.Sprintf("Proj %d-%d", time.Now().UnixNano()%1e6, seq.Add(1))
}

// writeTemp grava arquivo de teste e devolve o caminho.
func writeTemp(t *testing.T, rel, content string) string {
	t.Helper()
	return writeTempBytes(t, rel, []byte(content))
}

func writeTempBytes(t *testing.T, rel string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), rel)
	ok(t, os.MkdirAll(filepath.Dir(p), 0o755))
	ok(t, os.WriteFile(p, data, 0o644))
	return p
}

func goTo(page pw.Page, path string) error {
	_, err := page.Goto(path)
	return err
}

// editorText lê o documento do CodeMirror (gancho window.overtexEditor).
func editorText(t *testing.T, page pw.Page) string {
	t.Helper()
	v, err := page.Evaluate(`() => window.overtexEditor.state.doc.toString()`)
	ok(t, err)
	return v.(string)
}

func typeText(t *testing.T, page pw.Page, s string) {
	t.Helper()
	ok(t, page.Keyboard().Type(s))
}

func press(t *testing.T, page pw.Page, key string) {
	t.Helper()
	ok(t, page.Keyboard().Press(key))
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func timeout(ms float64) *float64 { return pw.Float(ms) }

func pwHasText(s string) pw.LocatorFilterOptions { return pw.LocatorFilterOptions{HasText: s} }

// waitEditor espera o documento aberto conter want (até 5s).
func waitEditor(t *testing.T, page pw.Page, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(editorText(t, page), want) {
		if time.Now().After(deadline) {
			t.Fatalf("editor sem %q", want)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// openProjectFile abre um arquivo pela aba Arquivos.
func openProjectFile(t *testing.T, page pw.Page, path string) {
	t.Helper()
	ok(t, page.GetByTestId("tab-files").Click())
	ok(t, page.Locator(`[data-testid=file-item][data-path="`+path+`"]`).Click())
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToHaveText(path))
	waitEditor(t, page, "\n")
	ok(t, page.GetByTestId("tab-outline").Click()) // volta ao sumário (aba padrão)
}
