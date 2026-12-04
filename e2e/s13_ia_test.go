//go:build e2e

package e2e

import (
	"testing"
)

// Um único teste mexe na config de IA (compartilhada pelo servidor de teste).
func TestS13_CA1_CA2_AssistenteIA(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	waitEditor(t, page, `\end{document}`)
	ok(t, page.GetByTestId("texpert").Click())
	ai := page.GetByTestId("ai")
	before := aiCalls.Load()

	// CA1: desligado; sem consentimento não ativa e nada é enviado
	ok(t, expect.Locator(ai).ToContainText("Desativado"))
	ok(t, ai.GetByTestId("ai-key").Fill("sk-ant-teste"))
	ok(t, ai.GetByTestId("ai-enable").Click())
	ok(t, expect.Locator(page.Locator(".toast").Last()).ToContainText("autorização"))
	ok(t, expect.Locator(ai.GetByTestId("ai-question")).ToHaveCount(0))
	ok(t, ai.GetByTestId("ai-consent").Check())
	ok(t, ai.GetByTestId("ai-enable").Click())

	// CA2: prévia mostra o texto exato antes de enviar
	ok(t, ai.GetByTestId("ai-question").Fill("Como faço negrito?"))
	ok(t, ai.GetByTestId("ai-include").Uncheck())
	ok(t, ai.GetByTestId("ai-review").Click())
	ok(t, expect.Locator(ai.GetByTestId("ai-preview").First()).ToHaveText("Pergunta: Como faço negrito?"))
	if aiCalls.Load() != before {
		t.Fatal("enviou antes de confirmar")
	}
	ok(t, ai.GetByTestId("ai-send").Click())
	ok(t, expect.Locator(ai.GetByTestId("ai-answer")).ToContainText(`\textbf{texto}`))
	if aiCalls.Load() != before+1 {
		t.Fatalf("chamadas: %d", aiCalls.Load()-before)
	}

	ok(t, ai.GetByTestId("ai-disable").Click())
	ok(t, expect.Locator(ai).ToContainText("Desativado"))
}
