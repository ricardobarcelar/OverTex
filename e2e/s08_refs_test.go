//go:build e2e

package e2e

import (
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

func selectValue(v string) pw.SelectOptionValues { return pw.SelectOptionValues{Values: &[]string{v}} }

func timeoutText(ms float64) pw.LocatorAssertionsToContainTextOptions {
	return pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(ms)}
}

func TestS08_CA1_CA2_CA3_AdicionarEBuscar(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-refs").Click())
	ok(t, expect.Locator(page.Locator(`[data-testid=ref-list] [data-key="exemplo2024"]`)).ToBeVisible())

	ok(t, page.GetByTestId("ref-add").Click())
	ok(t, page.GetByTestId("ref-author").Fill("Gonçalves, Ana\nLima, Bruno"))
	ok(t, page.GetByTestId("ref-title").Fill("Estudo de Caso"))
	ok(t, page.GetByTestId("ref-journal").Fill("Revista X"))
	ok(t, page.GetByTestId("ref-year").Fill("2019"))
	ok(t, page.GetByTestId("ref-save").Click())
	ok(t, expect.Locator(page.GetByTestId("ref-dialog")).ToHaveCount(0))
	item := page.Locator(`[data-testid=ref-list] [data-key="goncalves2019"]`)
	ok(t, expect.Locator(item).ToContainText("Gonçalves e Lima · 2019 · Revista X"))

	// CA1: ano
	_, err := page.GetByTestId("ref-search-field").SelectOption(selectValue("year"))
	ok(t, err)
	ok(t, page.GetByTestId("ref-search").Fill("2019"))
	ok(t, expect.Locator(page.Locator("[data-testid=ref-list] [data-testid=ref-item]")).ToHaveCount(1))
	// CA2: autor sem acento
	_, err = page.GetByTestId("ref-search-field").SelectOption(selectValue("author"))
	ok(t, err)
	ok(t, page.GetByTestId("ref-search").Fill("goncalves"))
	ok(t, expect.Locator(page.Locator("[data-testid=ref-list] [data-testid=ref-item]")).ToHaveCount(1))
	ok(t, page.GetByTestId("ref-search").Fill("silva"))
	ok(t, expect.Locator(page.Locator("[data-testid=ref-list] [data-testid=ref-item]")).ToHaveCount(1)) // exemplo2024: Silva, João

	// CA3: gravado no .bib
	ok(t, page.GetByTestId("tab-files").Click())
	ok(t, page.Locator(`[data-path="referencias.bib"]`).Click())
	waitEditor(t, page, "@article{goncalves2019,")
	waitEditor(t, page, "author  = {Gonçalves, Ana and Lima, Bruno}")
}

func TestS08_CA4_CitarNoTextoABNT(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	ok(t, page.GetByTestId("tb-cite").Click())
	ok(t, page.Locator(`[data-testid=cite-list] [data-key="exemplo2024"]`).Click())
	ok(t, expect.Locator(page.GetByTestId("cite-preview")).ToHaveText(`\cite{exemplo2024}`))
	ok(t, page.GetByTestId("cite-mode-text").Click())
	ok(t, expect.Locator(page.GetByTestId("cite-preview")).ToHaveText(`\citeonline{exemplo2024}`))
	ok(t, page.GetByTestId("cite-insert").Click())
	waitEditor(t, page, `\citeonline{exemplo2024}`)
}

func TestS08_CA6_ColarBibTeX(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-refs").Click())
	ok(t, page.GetByTestId("ref-add").Click())
	ok(t, page.GetByTestId("ref-tab-paste").Click())
	ok(t, page.GetByTestId("ref-bibtex").Fill("@book{exemplo2024, author={Outro, Autor}, title={Repetido}, year={2024}}\n@misc{site1, title={Um Site}, url={https://x.org}}"))
	ok(t, page.GetByTestId("ref-save").Click())
	ok(t, expect.Locator(page.Locator(`[data-testid=ref-list] [data-key="outro2024"]`)).ToBeVisible())
	ok(t, expect.Locator(page.Locator(`[data-testid=ref-list] [data-key="site1"]`)).ToBeVisible())
}

func TestS08_CA7_DOI(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-refs").Click())
	ok(t, page.GetByTestId("ref-add").Click())
	ok(t, page.GetByTestId("ref-tab-doi").Click())
	ok(t, page.GetByTestId("ref-doi").Fill("abc"))
	ok(t, page.GetByTestId("ref-doi-search").Click())
	ok(t, expect.Locator(page.GetByTestId("ref-error")).ToContainText("DOI inválido"))
	ok(t, page.GetByTestId("ref-doi").Fill("https://doi.org/10.1234/teste"))
	ok(t, page.GetByTestId("ref-doi-search").Click())
	ok(t, expect.Locator(page.GetByTestId("ref-title")).ToHaveValue("Aprendizado de Máquina na Prática"))
	ok(t, expect.Locator(page.GetByTestId("ref-author")).ToHaveValue("Silva, Ana\nCosta, Bruno"))
	ok(t, page.GetByTestId("ref-save").Click())
	ok(t, expect.Locator(page.Locator(`[data-testid=ref-list] [data-key="silva2020"]`)).ToBeVisible())
}

func TestS08_CA5_ReferenciaCruzadaDeTabela(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	ok(t, page.GetByTestId("tb-table").Click())
	ok(t, page.GetByTestId("caption").Fill("Notas dos alunos"))
	ok(t, page.GetByTestId("label").Fill("notas"))
	ok(t, expect.Locator(page.GetByTestId("table-preview")).ToContainText(`\label{tab:notas}`))
	ok(t, page.GetByTestId("table-insert").Click())
	waitEditor(t, page, `\label{tab:notas}`)
	press(t, page, "Control+End")
	typeText(t, page, "\nConforme ")
	ok(t, page.GetByTestId("tb-xref").Click())
	x := page.Locator(`[data-testid=xref-item][data-key="tab:notas"]`)
	ok(t, expect.Locator(x).ToContainText("Notas dos alunos"))
	ok(t, x.Click())
	waitEditor(t, page, `Conforme Tabela~\ref{tab:notas}`)
}

func TestS08_CA8_AvisoCitacaoInexistente(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-refs").Click())
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	typeText(t, page, `\cite{inexistente} \ref{nada}`)
	w := page.GetByTestId("ref-warning")
	ok(t, expect.Locator(w.First()).ToContainText("inexistente", timeoutText(6000)))
	ok(t, expect.Locator(w.Nth(1)).ToContainText("nada"))
}
