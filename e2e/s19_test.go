//go:build e2e

package e2e

import (
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

func completion(page pw.Page, text string) pw.Locator {
	return page.Locator(".cm-tooltip-autocomplete li").Filter(pwHasText(text)).First()
}

// S19 CA1–CA3: autocompletar rótulos, citações e ambientes.
func TestS19_CA1_CA2_CA3_Autocompletar(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, "\\section{Teste}\\label{sec:teste}\n\n")
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))
	typeText(t, page, "Ver \\ref{")
	ok(t, expect.Locator(completion(page, "sec:teste")).ToBeVisible())
	press(t, page, "Enter")
	waitEditor(t, page, `Ver \ref{sec:teste}`)
	press(t, page, "End")
	typeText(t, page, " e \\cite{exe")
	ok(t, expect.Locator(completion(page, "exemplo2024")).ToBeVisible())
	press(t, page, "Enter")
	waitEditor(t, page, `\cite{exemplo2024}`)
	press(t, page, "End")
	press(t, page, "Enter")
	typeText(t, page, "\\begin{ite")
	ok(t, expect.Locator(completion(page, "itemize")).ToBeVisible())
	press(t, page, "Enter")
	waitEditor(t, page, "\\begin{itemize}\n  \\item \n\\end{itemize}")
	typeText(t, page, "Primeiro")
	waitEditor(t, page, "\\item Primeiro\n\\end{itemize}")
	press(t, page, "Escape")
	typeText(t, page, " \\textb")
	ok(t, expect.Locator(completion(page, `\textbf`)).ToBeVisible())
}

// S19 CA4: erro de compilação sublinhado na linha.
func TestS19_CA4_ErroNaLinha(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, "\\comandoinexistente\n\n")
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.Locator(".cm-lintRange-error")).ToHaveCount(1, pw.LocatorAssertionsToHaveCountOptions{Timeout: timeout(60000)}))
	ok(t, expect.Locator(page.Locator(".cm-lintRange-error")).ToContainText(`\comandoinexistente`))
}
