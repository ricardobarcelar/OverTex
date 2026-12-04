//go:build e2e

package e2e

import (
	"testing"
)

const nestedList = "\\begin{enumerate}\n  \\item Um\n  \\begin{itemize}\n    \\item Um.a\n  \\end{itemize}\n  \\item Dois\n\\end{enumerate}\n\n"

// S16 CA1 + CA2 + CA4: lista aninhada editável, Tab cria subitem, dica no visual.
func TestS16_CA1_CA2_CA4_ListaAninhada(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, nestedList)
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))
	toVisual(t, page)
	doc := page.GetByTestId("visual-doc")
	ok(t, expect.Locator(doc.Locator("ol > li > ul > li").Filter(pwHasText("Um.a"))).ToHaveCount(1))
	ok(t, expect.Locator(page.GetByTestId("raw-block").Filter(pwHasText("Lista"))).ToHaveCount(0))

	ok(t, doc.Locator("ol > li > ul > li").Filter(pwHasText("Um.a")).Click())
	ok(t, expect.Locator(page.GetByTestId("texpert-tip")).ToContainText("Tab cria subitem"))
	press(t, page, "End")
	typeText(t, page, " editado")
	waitEditor(t, page, "    \\item Um.a editado\n  \\end{itemize}")

	ok(t, doc.Locator("ol > li > p").Filter(pwHasText("Dois")).Click())
	press(t, page, "End")
	press(t, page, "Enter")
	typeText(t, page, "Sub")
	press(t, page, "Tab")
	waitEditor(t, page, "  \\item Dois\n  \\begin{itemize}\n    \\item Sub\n  \\end{itemize}\n\\end{enumerate}")
}

// S16 CA3: tabela com fórmula abre como tabela (não bruto) e reabre o assistente.
func TestS16_CA3_TabelaComFormula(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	waitEditor(t, page, `\end{document}`)
	toVisual(t, page)
	ok(t, page.GetByTestId("visual-doc").Locator("p").Filter(pwHasText("Descreva o método")).Click())
	ok(t, page.GetByTestId("tb-table").Click())
	ok(t, page.GetByTestId("cell-0-0").Fill("Grandeza"))
	ok(t, page.GetByTestId("cell-1-0").Fill("$x^2$"))
	ok(t, page.GetByTestId("table-insert").Click())
	waitEditor(t, page, "$x^2$ &")
	tbl := page.GetByTestId("v-table")
	ok(t, expect.Locator(tbl).ToBeVisible())
	ok(t, tbl.Click())
	ok(t, expect.Locator(page.GetByTestId("cell-1-0")).ToHaveValue("$x^2$"))
}
