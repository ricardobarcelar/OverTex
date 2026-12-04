//go:build e2e

package e2e

import (
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

// insertBeforeEnd insere texto antes de \end{document} e deixa o cursor no fim dele.
func insertBeforeEnd(t *testing.T, page pw.Page, text string) {
	t.Helper()
	waitEditor(t, page, `\end{document}`)
	_, err := page.Evaluate(`(text) => {
		const v = window.overtexEditor;
		const at = v.state.doc.toString().lastIndexOf('\\end{document}');
		v.dispatch({ changes: { from: at, insert: text }, selection: { anchor: at + text.length } });
		v.focus();
	}`, text)
	ok(t, err)
}

func TestS12_CA1_ExplicaECorrigeErro(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, "A velocidade v_0 é alta.\n\n")
	ok(t, page.GetByTestId("compile").Click())
	adv := page.GetByTestId("advice").Filter(pwHasText("fórmula")).First()
	ok(t, expect.Locator(adv).ToBeVisible(pw.LocatorAssertionsToBeVisibleOptions{Timeout: timeout(60000)}))
	ok(t, adv.GetByTestId("fix").Click())
	waitEditor(t, page, "A velocidade $v_0$ é alta.")
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToContainText("Compilado", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(60000)}))
}

func TestS12_CA4_RevisaoDoArquivo(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, "Cresceu 50% no ano.\n\nEle disse \"oi\"... e saiu.\n\n")
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))
	ok(t, page.GetByTestId("texpert").Click())
	dlg := page.GetByTestId("texpert-dialog")
	lint := dlg.GetByTestId("lint").Filter(pwHasText("comentário"))
	ok(t, expect.Locator(lint).ToBeVisible())
	ok(t, lint.GetByTestId("lint-fix").Click())
	waitEditor(t, page, `Cresceu 50\% no ano.`)
	ok(t, expect.Locator(lint).ToHaveCount(0))
	ok(t, dlg.GetByTestId("fix-all").Click())
	waitEditor(t, page, "Ele disse ``oi''\\ldots{} e saiu.")
	ok(t, expect.Locator(dlg.GetByTestId("lints-empty")).ToBeVisible())
}

func TestS12_CA5_DicaPeloContexto(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, "\\begin{figure}\n\\centering\n")
	ok(t, expect.Locator(page.GetByTestId("texpert-tip")).ToContainText("Figura"))
	insertBeforeEnd(t, page, "\\end{figure}\nTexto $x")
	ok(t, expect.Locator(page.GetByTestId("texpert-tip")).ToContainText("Símbolos"))
}
