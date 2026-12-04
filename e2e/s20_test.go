//go:build e2e

package e2e

import (
	"regexp"
	"strings"
	"testing"
)

// S20 CA2, CA3: total no rodapé atualiza ao salvar; resumo curto tem aviso.
func TestS20_CA2_CA3_ContagemPalavras(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	wc := page.GetByTestId("word-count")
	ok(t, expect.Locator(wc).ToHaveText(regexp.MustCompile(`^\d[\d.]* palavras$`)))
	before, _ := wc.TextContent()
	insertBeforeEnd(t, page, "\\begin{abstract}\n"+strings.Repeat("palavra ", 100)+"\n\\end{abstract}\n")
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))
	ok(t, expect.Locator(wc).Not().ToHaveText(before))
	ok(t, wc.Click())
	ok(t, expect.Locator(page.GetByTestId("wc-abstract").Last()).ToContainText("100 palavras"))
	ok(t, expect.Locator(page.GetByTestId("wc-abstract").Last()).ToContainText("abaixo de 150"))
}
