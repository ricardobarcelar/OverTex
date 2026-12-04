//go:build e2e

package e2e

import (
	"testing"
)

// S18 CA1–CA3: corretor no idioma do documento, comandos excluídos, preferência.
func TestS18_Ortografia(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	content := page.Locator(".cm-content")
	ok(t, expect.Locator(content).ToHaveAttribute("spellcheck", "true"))
	ok(t, expect.Locator(content).ToHaveAttribute("lang", "pt-BR"))
	waitEditor(t, page, "\\chapter")
	_, err := page.Evaluate(`(t) => { const v = window.overtexEditor; v.dispatch({ changes: { from: v.state.doc.length, insert: t } }); }`, "\nTexto \\textbf{forte} e \\cite{chave2020}.\n")
	ok(t, err)
	ok(t, expect.Locator(content.Locator(`[spellcheck="false"]`).Filter(pwHasText(`\cite{chave2020}`))).ToHaveCount(1))
	ok(t, expect.Locator(content.Locator(`[spellcheck="false"]`).Filter(pwHasText("forte"))).ToHaveCount(0))
	toVisual(t, page)
	ok(t, expect.Locator(page.GetByTestId("visual-doc")).ToHaveAttribute("lang", "pt-BR"))
	dlg := openPrefs(t, page)
	ok(t, dlg.GetByTestId("pref-spell").Uncheck())
	ok(t, expect.Locator(page.GetByTestId("visual-doc")).ToHaveAttribute("spellcheck", "false"))
	ok(t, expect.Locator(content).ToHaveAttribute("spellcheck", "false"))
}
