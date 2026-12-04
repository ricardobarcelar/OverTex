//go:build e2e

package e2e

import (
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

// S17 CA1 + CA2: texto → PDF (destaque) e PDF → texto (duplo clique).
func TestS17_CA1_CA2_SyncTeX(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	openProjectFile(t, page, "main.tex")
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToContainText("Compilado", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(60000)}))
	ok(t, expect.Locator(page.GetByTestId("pdf-page").First().Locator("canvas")).ToBeVisible())
	// cursor na linha do \section{Introdução}
	_, err := page.Evaluate(`() => {
		const v = window.overtexEditor;
		const at = v.state.doc.toString().indexOf('\\section{');
		v.dispatch({ selection: { anchor: at } });
	}`)
	ok(t, err)
	ok(t, page.GetByTestId("tb-sync").Click())
	mark := page.GetByTestId("pdf-mark")
	ok(t, expect.Locator(mark).ToBeVisible())
	box, err := mark.BoundingBox()
	ok(t, err)
	// volta ao topo do editor e dá duplo clique no trecho destacado
	_, err = page.Evaluate(`() => window.overtexEditor.dispatch({ selection: { anchor: 0 } })`)
	ok(t, err)
	ok(t, page.Mouse().Dblclick(box.X+20, box.Y+box.Height/2))
	ok(t, expect.Locator(page.Locator(".cm-activeLine")).ToContainText(`\section{`))
}

// S30 CA1: Preferências mostram o estado das ferramentas.
func TestS30_FerramentasNasPreferencias(t *testing.T) {
	page := newPage(t)
	ok(t, goTo(page, "/"))
	dlg := openPrefs(t, page)
	tex := dlg.GetByTestId("tool-tex")
	ok(t, expect.Locator(tex).ToBeVisible())
	if hasLatex() {
		ok(t, expect.Locator(tex).ToContainText("instalado no sistema"))
	} else {
		ok(t, expect.Locator(tex.GetByTestId("install-tex")).ToBeVisible())
	}
}
