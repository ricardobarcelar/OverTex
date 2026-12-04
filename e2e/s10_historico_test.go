//go:build e2e

package e2e

import (
	"strings"
	"testing"
	"time"

	pw "github.com/mxschmitt/playwright-go"
)

// waitEditorNot espera o documento aberto NÃO conter s (até 5s).
func waitEditorNot(t *testing.T, page pw.Page, s string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for strings.Contains(editorText(t, page), s) {
		if time.Now().After(deadline) {
			t.Fatalf("editor ainda tem %q", s)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// clickConfirm clica duas vezes (botão com confirmação).
func clickConfirm(t *testing.T, l pw.Locator) {
	t.Helper()
	ok(t, l.Click())
	ok(t, expect.Locator(l).ToContainText("Confirmar?"))
	ok(t, l.Click())
}

func TestS10_CA1_a_CA5_Historico(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	typeText(t, page, "\n% marcador-historico\n")
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))

	ok(t, page.GetByTestId("history").Click())
	dlg := page.GetByTestId("history-dialog")
	items := dlg.GetByTestId("version-item")
	// CA1
	ok(t, expect.Locator(items.Last()).ToContainText("Projeto criado"))

	// CA2
	ok(t, dlg.GetByTestId("version-name").Fill("Enviado ao orientador"))
	ok(t, dlg.GetByTestId("version-save").Click())
	ok(t, expect.Locator(items.First()).ToContainText("Enviado ao orientador"))
	ok(t, expect.Locator(items.First()).ToContainText("manual"))
	ok(t, expect.Locator(items).ToHaveCount(2))
	ok(t, dlg.GetByTestId("version-save").Click()) // sem mudança: não cria
	ok(t, expect.Locator(page.Locator(".toast").Last()).ToContainText("Nenhuma mudança"))
	ok(t, expect.Locator(items).ToHaveCount(2))

	// CA3
	diff := dlg.GetByTestId("diff")
	ok(t, expect.Locator(diff.Locator(".dl.add").Last()).ToContainText("% marcador-historico"))
	ok(t, expect.Locator(diff.Locator(".dstat")).ToContainText("+2"))

	// CA5: projeto volta à 1ª versão
	ok(t, items.Last().Click())
	ok(t, expect.Locator(diff).ToContainText("Projeto criado"))
	clickConfirm(t, diff.GetByTestId("restore-project"))
	ok(t, expect.Locator(items.First()).ToContainText("Restaurado o projeto"))
	waitEditorNot(t, page, "marcador-historico")

	// CA4: arquivo volta à versão manual
	ok(t, items.Filter(pwHasText("Enviado ao orientador")).Click())
	ok(t, expect.Locator(diff).ToContainText("O que mudou"))
	clickConfirm(t, diff.GetByTestId("diff-file").First().GetByTestId("restore-file"))
	ok(t, expect.Locator(items.First()).ToContainText("Restaurado"))
	waitEditor(t, page, "% marcador-historico")
}
