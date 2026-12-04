//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

const sbcTex = "\\documentclass[12pt]{article}\n\\usepackage{graphicx,url}\n\\usepackage[utf8]{inputenc}\n\\usepackage[latin1]{inputenc}\n\n\\begin{document}\n\\section{Introdução}\nOlá\n\\end{document}\n"

// S14 CA1: pasta com lixo de compilação (escolhida pelo seletor de pasta).
func TestS14_CA1_PastaSemLixo(t *testing.T) {
	page := newPage(t)
	dir := filepath.Join(t.TempDir(), "template-latex")
	for name, body := range map[string]string{"sbc-template.tex": sbcTex, "sbc-template.sty": "%", "sbc.bst": "%", "sbc-template.aux": "x", "sbc-template.log": "x"} {
		ok(t, os.MkdirAll(dir, 0o755))
		ok(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
	}
	openNewProject(t, page)
	ok(t, page.GetByTestId("template-folder").SetInputFiles(dir))
	ok(t, expect.Locator(page.GetByTestId("template-summary")).ToContainText("template-latex"))
	name := uniqueName()
	ok(t, page.GetByTestId("project-name").Fill(name))
	ok(t, page.GetByTestId("create-project").Click())
	ok(t, expect.Locator(page.GetByTestId("project-title")).ToHaveText(name))
	ok(t, page.GetByTestId("tab-files").Click())
	files := page.GetByTestId("file-item")
	ok(t, expect.Locator(files.Filter(pwHasText("sbc.bst"))).ToHaveCount(1))
	ok(t, expect.Locator(files.Filter(pwHasText(".aux"))).ToHaveCount(0))
	ok(t, expect.Locator(files.Filter(pwHasText(".log"))).ToHaveCount(0))
}

// S14 CA3: inputenc repetido → Corrigir comenta a linha latin1 e compila.
func TestS14_CA3_CorrigeInputencRepetido(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	uploadProject(t, page, writeTemp(t, "sbc.tex", sbcTex))
	openProjectFile(t, page, "sbc.tex")
	ok(t, page.GetByTestId("compile").Click())
	adv := page.GetByTestId("advice").Filter(pwHasText("inputenc")).First()
	ok(t, expect.Locator(adv).ToBeVisible(pw.LocatorAssertionsToBeVisibleOptions{Timeout: timeout(60000)}))
	ok(t, adv.GetByTestId("fix").Click())
	waitEditor(t, page, `% \usepackage[latin1]{inputenc}`)
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToContainText("Compilado", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(60000)}))
}

func openPrefs(t *testing.T, page pw.Page) pw.Locator {
	t.Helper()
	ok(t, page.GetByTestId("prefs").Click())
	dlg := page.GetByTestId("prefs-dialog")
	ok(t, expect.Locator(dlg).ToBeVisible())
	return dlg
}

func cssOf(t *testing.T, page pw.Page, sel, prop string) string {
	t.Helper()
	v, err := page.Locator(sel).First().Evaluate(`(el, p) => getComputedStyle(el)[p]`, prop)
	ok(t, err)
	return v.(string)
}

// S15 CA1 + CA5: fonte da interface muda na hora, persiste e volta ao padrão.
func TestS15_CA1_CA5_FonteDaInterface(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	if got := cssOf(t, page, ".topbar .title", "fontSize"); got != "13px" {
		t.Fatalf("padrão: %s", got)
	}
	dlg := openPrefs(t, page)
	ok(t, dlg.GetByTestId("pref-uiFont").Fill("15"))
	ok(t, page.Keyboard().Press("Escape"))
	if got := cssOf(t, page, ".topbar .title", "fontSize"); got != "15px" {
		t.Fatalf("depois: %s", got)
	}
	_, err := page.Reload()
	ok(t, err)
	ok(t, expect.Locator(page.GetByTestId("project-view")).ToBeVisible())
	if got := cssOf(t, page, ".topbar .title", "fontSize"); got != "15px" {
		t.Fatalf("após recarregar: %s", got)
	}
	dlg = openPrefs(t, page)
	ok(t, dlg.GetByTestId("prefs-reset").Click())
	if got := cssOf(t, page, ".topbar .title", "fontSize"); got != "13px" {
		t.Fatalf("restaurado: %s", got)
	}
	ok(t, expect.Locator(dlg.GetByTestId("pref-uiFont")).ToHaveValue("13"))
}

// S15 CA2: fonte do editor de código muda na hora.
func TestS15_CA2_FonteDoEditor(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	dlg := openPrefs(t, page)
	ok(t, dlg.GetByTestId("pref-editorFont").Fill("16"))
	if got := cssOf(t, page, ".cm-editor", "fontSize"); got != "16px" {
		t.Fatalf("editor: %s", got)
	}
	ok(t, dlg.GetByTestId("pref-wrap").Uncheck())
	ok(t, expect.Locator(page.Locator(".cm-lineWrapping")).ToHaveCount(0))
}

// S15 CA3: tema claro com fundo #F8FAFD.
func TestS15_CA3_TemaClaro(t *testing.T) {
	page := newPage(t)
	ok(t, goTo(page, "/"))
	dlg := openPrefs(t, page)
	_, err := dlg.GetByTestId("pref-theme").SelectOption(pw.SelectOptionValues{Values: &[]string{"light"}})
	ok(t, err)
	ok(t, expect.Locator(page.Locator("html")).ToHaveAttribute("data-theme", "light"))
	if bg := cssOf(t, page, "body", "backgroundColor"); bg != "rgb(248, 250, 253)" {
		t.Errorf("fundo: %s", bg)
	}
}

// S15 CA4: baixar PDF (navegador).
func TestS15_CA4_BaixarPDF(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	name := createProject(t, page, "artigo")
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToContainText("Compilado", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(60000)}))
	dl, err := page.ExpectDownload(func() error { return page.GetByTestId("pdf-download").Click() })
	ok(t, err)
	if dl.SuggestedFilename() != name+".pdf" {
		t.Errorf("nome: %s", dl.SuggestedFilename())
	}
	p, err := dl.Path()
	ok(t, err)
	b, err := os.ReadFile(p)
	ok(t, err)
	if !strings.HasPrefix(string(b), "%PDF") {
		t.Error("não é PDF")
	}
}
