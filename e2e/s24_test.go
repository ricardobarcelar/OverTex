//go:build e2e

package e2e

import (
	"testing"
)

// S24 CA1–CA3: buscar em vários arquivos, palavra inteira, substituir tudo.
func TestS24_CA1_CA2_CA3_BuscarSubstituir(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-search").Click())
	files := page.GetByTestId("search-file")

	// CA3: palavra inteira
	ok(t, page.GetByTestId("search-wholeWord").Click())
	ok(t, page.GetByTestId("search-input").Fill("trabalho"))
	ok(t, expect.Locator(page.Locator(`[data-testid=search-file][data-file="capitulos/introducao.tex"]`)).ToBeVisible())
	ok(t, expect.Locator(page.Locator(`[data-testid=search-file][data-file="capitulos/conclusao.tex"]`)).ToHaveCount(0))

	// CA1: dois arquivos; clique abre na linha
	ok(t, page.GetByTestId("search-input").Fill("trabalhos"))
	ok(t, expect.Locator(files).ToHaveCount(2))
	ok(t, page.Locator(`[data-file="capitulos/conclusao.tex"] [data-testid=search-hit]`).Click())
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToContainText("conclusao.tex"))

	// CA2: substituir tudo
	ok(t, page.GetByTestId("replace-input").Fill("estudos"))
	ok(t, page.GetByTestId("replace-all").Click())
	waitEditor(t, page, "conclusões e estudos futuros")
	ok(t, expect.Locator(page.GetByTestId("search-summary")).ToHaveText("Nada encontrado."))
}
