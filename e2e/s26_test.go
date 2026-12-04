//go:build e2e

package e2e

import (
	"regexp"
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

// S26 CA1/CA2: "Só este capítulo" compila parcial; desligado, compila tudo.
func TestS26_CA1_CA2_SoEsteCapitulo(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("outline-item").Filter(pwHasText("Metodologia")).First().Click())
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToContainText("metodologia.tex"))
	status := page.Locator(".statusbar").GetByText(regexp.MustCompile(`^(Compilado|Com erros)`))
	long := pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(90000)}
	ok(t, page.GetByTestId("compile-partial").Check())
	ok(t, expect.Locator(status).ToContainText("(só metodologia.tex)", long))
	ok(t, page.GetByTestId("compile-partial").Uncheck())
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(status).Not().ToContainText("só", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(90000)}))
}
