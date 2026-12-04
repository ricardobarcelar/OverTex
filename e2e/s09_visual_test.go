//go:build e2e

package e2e

import (
	"strings"
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

func toVisual(t *testing.T, page pw.Page) {
	t.Helper()
	ok(t, page.GetByTestId("mode-visual").Click())
	ok(t, expect.Locator(page.GetByTestId("visual-doc")).ToBeVisible())
}

func TestS09_CA1_CA4_IdaEVoltaPreservaTexto(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, "\\comandoDesconhecido{x}\n\n")
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))
	before := editorText(t, page)
	toVisual(t, page)
	// CA4: comando desconhecido aparece como bloco LaTeX bruto
	raw := page.GetByTestId("raw-block").Filter(pwHasText("Comando LaTeX"))
	ok(t, expect.Locator(raw.Last()).ToBeVisible())
	ok(t, expect.Locator(page.GetByTestId("visual-doc").Locator("h2").First()).ToHaveText("Introdução"))
	ok(t, page.GetByTestId("mode-code").Click())
	ok(t, expect.Locator(page.GetByTestId("editor")).ToBeVisible())
	if got := editorText(t, page); got != before {
		t.Fatalf("texto mudou ao ir e voltar:\n%q\n---\n%q", before, got)
	}
}

func TestS09_CA2_NegritoNoVisual(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	waitEditor(t, page, `\end{document}`)
	toVisual(t, page)
	p := page.GetByTestId("visual-doc").Locator("p").Filter(pwHasText("Escreva a introdução"))
	ok(t, p.Click())
	press(t, page, "End")
	typeText(t, page, " palavra")
	for range 7 {
		press(t, page, "Shift+ArrowLeft")
	}
	ok(t, page.GetByTestId("tb-bold").Click())
	ok(t, expect.Locator(p.Locator("strong")).ToHaveText("palavra"))
	waitEditor(t, page, `\textbf{palavra}`)
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))
	// seção nova pela barra vira \section
	press(t, page, "End")
	press(t, page, "Enter")
	typeText(t, page, "Discussão")
	ok(t, page.GetByTestId("tb-section").Click())
	waitEditor(t, page, "\\section{Discussão}")
}

func TestS09_CA3_TabelaReabreAssistente(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	waitEditor(t, page, `\end{document}`)
	toVisual(t, page)
	ok(t, page.GetByTestId("visual-doc").Locator("p").Filter(pwHasText("Descreva o método")).Click())
	ok(t, page.GetByTestId("tb-table").Click())
	ok(t, page.GetByTestId("cell-0-0").Fill("Nome"))
	ok(t, page.GetByTestId("cell-1-0").Fill("Ana"))
	ok(t, page.GetByTestId("caption").Fill("Participantes"))
	ok(t, page.GetByTestId("table-insert").Click())
	tbl := page.GetByTestId("v-table")
	ok(t, expect.Locator(tbl).ToContainText("Ana"))
	waitEditor(t, page, `\caption{Participantes}`)

	ok(t, tbl.Click())
	ok(t, expect.Locator(page.GetByTestId("table-dialog")).ToBeVisible())
	ok(t, expect.Locator(page.GetByTestId("cell-0-0")).ToHaveValue("Nome"))
	ok(t, expect.Locator(page.GetByTestId("cell-1-0")).ToHaveValue("Ana"))
	ok(t, expect.Locator(page.GetByTestId("caption")).ToHaveValue("Participantes"))
	ok(t, page.GetByTestId("cell-1-0").Fill("Bia"))
	ok(t, page.GetByTestId("table-insert").Click())
	ok(t, expect.Locator(tbl).ToContainText("Bia"))
	waitEditor(t, page, "Bia")
	if n := strings.Count(editorText(t, page), `\caption{Participantes}`); n != 1 {
		t.Errorf("tabela duplicada: %d", n)
	}
}
