//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

func TestS02_CA11_SoEnvioDeTemplate(t *testing.T) {
	page := newPage(t)
	openNewProject(t, page)
	ok(t, expect.Locator(page.GetByTestId("dropzone")).ToBeVisible())
	ok(t, expect.Locator(page.Locator("[data-template]")).ToHaveCount(0))
	ok(t, expect.Locator(page.GetByTestId("create-project")).ToBeDisabled())
}

func TestS02_CA1_ZipCriaProjetoComPrincipal(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	// 1ª abertura vai ao 1º capítulo, onde se escreve
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToHaveText("capitulos/introducao.tex"))
	ok(t, page.GetByTestId("tab-files").Click())
	ok(t, expect.Locator(page.Locator(`[data-path="capitulos/introducao.tex"]`)).ToBeVisible())
	ok(t, expect.Locator(page.Locator(`[data-path="main.tex"] [data-testid=main-badge]`)).ToBeVisible())
	ok(t, expect.Locator(page.Locator(`[data-path^="modelo-"]`)).ToHaveCount(0))
}

func TestS02_CA3_TexUnicoENomeAutomatico(t *testing.T) {
	page := newPage(t)
	p := writeTemp(t, "artigo_sbc_2026.tex", "\\documentclass{article}\n\\begin{document}\n\\section{Única}\n\\end{document}\n")
	openNewProject(t, page)
	ok(t, page.GetByTestId("template-file").SetInputFiles(p))
	ok(t, expect.Locator(page.GetByTestId("project-name")).ToHaveValue("artigo sbc 2026"))
	ok(t, page.GetByTestId("project-name").Fill(uniqueName()))
	ok(t, page.GetByTestId("create-project").Click())
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToHaveText("artigo_sbc_2026.tex"))
	ok(t, expect.Locator(page.GetByTestId("outline-item")).ToHaveText([]string{"Única"}))
}

func TestS02_CA4_TemplateInvalidoMostraErro(t *testing.T) {
	page := newPage(t)
	p := writeTemp(t, "capitulo.tex", "\\section{Sem documentclass}")
	openNewProject(t, page)
	ok(t, page.GetByTestId("template-file").SetInputFiles(p))
	ok(t, page.GetByTestId("create-project").Click())
	ok(t, expect.Locator(page.GetByTestId("create-error")).ToContainText("principal"))
	ok(t, expect.Locator(page.GetByTestId("project-view")).ToHaveCount(0))
}

func TestS02_CA6_NomeDuplicado(t *testing.T) {
	page := newPage(t)
	name := createProject(t, page, "abntex2")
	openNewProject(t, page)
	ok(t, page.GetByTestId("template-file").SetInputFiles(zips["artigo"]))
	ok(t, page.GetByTestId("project-name").Fill(name))
	ok(t, page.GetByTestId("create-project").Click())
	ok(t, expect.Locator(page.GetByTestId("create-error")).ToContainText("já existe"))
}

func TestS02_CA10_TornarPrincipal(t *testing.T) {
	page := newPage(t)
	doc := func(sec string) string {
		return "\\documentclass{article}\n\\begin{document}\n\\section{" + sec + "}\n\\end{document}\n"
	}
	dir := t.TempDir()
	a := filepath.Join(dir, "main.tex")
	b := filepath.Join(dir, "versao-curta.tex")
	ok(t, os.WriteFile(a, []byte(doc("Longa")), 0o644))
	ok(t, os.WriteFile(b, []byte(doc("Curta")), 0o644))
	uploadProject(t, page, a, b)
	ok(t, expect.Locator(page.GetByTestId("outline-item")).ToHaveText([]string{"Longa"}))
	ok(t, expect.Locator(page.GetByTestId("make-main")).ToBeHidden())
	ok(t, page.GetByTestId("tab-files").Click())
	ok(t, page.Locator(`[data-path="versao-curta.tex"]`).Click())
	ok(t, page.GetByTestId("make-main").Click())
	ok(t, expect.Locator(page.Locator(`[data-path="versao-curta.tex"] [data-testid=main-badge]`)).ToBeVisible())
	ok(t, page.GetByTestId("tab-outline").Click())
	ok(t, expect.Locator(page.GetByTestId("outline-item")).ToHaveText([]string{"Curta"}))
}

func TestS02_CA8_AutosavePersiste(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	typeText(t, page, "\nTexto salvo automaticamente.")
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo", pw.LocatorAssertionsToHaveTextOptions{Timeout: timeout(5000)}))
	_, err := page.Reload()
	ok(t, err)
	ok(t, expect.Locator(page.Locator(".cm-content")).ToContainText("Texto salvo automaticamente."))
}

func TestS02_CA9_NovoArquivoNaArvore(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-files").Click())
	ok(t, page.GetByTestId("new-file").Click())
	ok(t, page.GetByTestId("new-file-name").Fill("capitulos/resultados"))
	ok(t, page.GetByTestId("new-file-name").Press("Enter"))
	ok(t, expect.Locator(page.Locator(`[data-path="capitulos/resultados.tex"]`)).ToBeVisible())
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToHaveText("capitulos/resultados.tex"))
}

func TestS03_CA1_SumarioABNT(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	items := page.GetByTestId("outline-item").And(page.Locator(".lvl-1"))
	ok(t, expect.Locator(items).ToHaveText([]string{"Introdução", "Referencial Teórico", "Metodologia", "Conclusão"}))
}

func TestS03_CA3_SumarioAbreArquivoNaLinha(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("outline-item").Filter(pw.LocatorFilterOptions{HasText: "Metodologia"}).Click())
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToHaveText("capitulos/metodologia.tex"))
	ok(t, expect.Locator(page.Locator(".cm-activeLine")).ToContainText(`\chapter{Metodologia}`))
}

func TestS03_CA4_NegritoNaSelecao(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	typeText(t, page, "\nimportante")
	press(t, page, "Shift+Home")
	ok(t, page.GetByTestId("tb-bold").Click())
	if txt := editorText(t, page); !strings.Contains(txt, `\textbf{importante}`) {
		t.Fatal(txt)
	}
}

func TestS03_CA5_EditarAtualizaSumario(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	ok(t, page.GetByTestId("tb-section").Click())
	typeText(t, page, "Discussão")
	item := page.GetByTestId("outline-item").Filter(pw.LocatorFilterOptions{HasText: "Discussão"})
	ok(t, expect.Locator(item).ToBeVisible(pw.LocatorAssertionsToBeVisibleOptions{Timeout: timeout(5000)}))
}
