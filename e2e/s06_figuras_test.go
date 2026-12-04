//go:build e2e

package e2e

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func pngBytes() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 40, 24))
	for x := 0; x < 40; x++ {
		for y := 0; y < 24; y++ {
			img.Set(x, y, color.RGBA{uint8(x * 6), 120, 200, 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func TestS06_CA1_CA2_CA3_EnviarEInserirFigura(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	ok(t, page.GetByTestId("tb-figure").Click())
	ok(t, expect.Locator(page.GetByTestId("figure-dialog")).ToBeVisible())
	ok(t, expect.Locator(page.GetByTestId("figure-insert")).ToBeDisabled())

	p := writeTempBytes(t, "Gráfico 1.PNG", pngBytes())
	ok(t, page.GetByTestId("image-file").SetInputFiles(p))
	sel := page.Locator(`[data-testid=gallery-item].selected`)
	ok(t, expect.Locator(sel).ToHaveAttribute("data-path", "figuras/grafico-1.png"))

	ok(t, page.GetByTestId("figure-caption").Fill("Arquitetura"))
	ok(t, page.GetByTestId("figure-label").Fill("arq"))
	prev := expect.Locator(page.GetByTestId("figure-preview"))
	ok(t, prev.ToContainText(`\includegraphics[width=0.8\linewidth]{figuras/grafico-1.png}`))
	ok(t, prev.ToContainText(`\caption{Arquitetura}`))
	ok(t, page.GetByTestId("figure-insert").Click())
	ok(t, expect.Locator(page.GetByTestId("figure-dialog")).ToHaveCount(0))
	if txt := editorText(t, page); !strings.Contains(txt, `\label{fig:arq}`) {
		t.Fatal(txt)
	}
	ok(t, page.GetByTestId("tab-files").Click())
	ok(t, expect.Locator(page.Locator(`[data-path="figuras/grafico-1.png"] img`)).ToBeVisible())
}

func TestS06_CA4_ArrastarImagemParaEditor(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	_, err := page.Evaluate(`async (b64) => {
		const bin = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
		const dt = new DataTransfer();
		dt.items.add(new File([bin], 'foto campo.png', { type: 'image/png' }));
		const host = document.querySelector('[data-testid=editor]');
		host.dispatchEvent(new DragEvent('dragover', { dataTransfer: dt, bubbles: true, cancelable: true }));
		host.dispatchEvent(new DragEvent('drop', { dataTransfer: dt, bubbles: true, cancelable: true }));
	}`, base64.StdEncoding.EncodeToString(pngBytes()))
	ok(t, err)
	ok(t, expect.Locator(page.GetByTestId("figure-dialog")).ToBeVisible())
	ok(t, expect.Locator(page.Locator(`[data-testid=gallery-item].selected`)).ToHaveAttribute("data-path", "figuras/foto-campo.png"))
	ok(t, expect.Locator(page.GetByTestId("figure-insert")).ToBeEnabled())
}

func TestS06_CA7_SVGRecusado(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("tb-figure").Click())
	p := writeTemp(t, "logo.svg", "<svg xmlns='http://www.w3.org/2000/svg'/>")
	ok(t, page.GetByTestId("image-file").SetInputFiles(p))
	ok(t, expect.Locator(page.GetByTestId("figure-error")).ToContainText("PDF ou PNG"))
	ok(t, expect.Locator(page.GetByTestId("gallery-item")).ToHaveCount(0))
}
