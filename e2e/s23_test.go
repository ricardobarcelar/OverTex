//go:build e2e

package e2e

import (
	"testing"
)

// PNG 1×1 válido.
const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8DwHwAFBQIAX8jx0gAAAABJRU5ErkJggg=="

// S23 CA1: colar PNG no editor envia a imagem e abre o assistente pré-selecionado.
func TestS23_CA1_ColarImagem(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	_, err := page.Evaluate(`(b64) => {
		const bin = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
		const dt = new DataTransfer();
		dt.items.add(new File([bin], "image.png", { type: "image/png" }));
		document.querySelector(".cm-content").dispatchEvent(new ClipboardEvent("paste", { clipboardData: dt, bubbles: true, cancelable: true }));
	}`, tinyPNG)
	ok(t, err)
	ok(t, expect.Locator(page.GetByTestId("figure-insert")).ToBeEnabled())
	ok(t, page.GetByTestId("figure-insert").Click())
	waitEditor(t, page, `\includegraphics`)
	waitEditor(t, page, `/imagem-`)
}
