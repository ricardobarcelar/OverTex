//go:build e2e

package e2e

import (
	"strings"
	"testing"
)

func TestS07_CA1_SimboloDentroEForaDeMath(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	typeText(t, page, "\nfora ")
	ok(t, page.GetByTestId("tb-symbols").Click())
	ok(t, page.Locator(`[data-testid=symbol-popover] [data-latex="\\alpha"]`).Click())
	ok(t, expect.Locator(page.Locator(".cm-activeLine")).ToContainText(`fora $\alpha$`))
	typeText(t, page, " e $x + ")
	ok(t, page.Locator(`[data-testid=symbol-popover] [data-latex="\\alpha"]`).Click())
	ok(t, expect.Locator(page.Locator(".cm-activeLine")).ToContainText(`e $x + \alpha`))
}

func TestS07_CA6_ConjuntoGaranteAmssymb(t *testing.T) {
	page := newPage(t)
	p := writeTemp(t, "main.tex", "\\documentclass{article}\n\\begin{document}\nTexto\n\\end{document}\n")
	uploadProject(t, page, p)
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	ok(t, page.GetByTestId("tb-symbols").Click())
	ok(t, page.Locator(`[data-testid=symbol-popover] .sym-tabs button`).Filter(pwHasText("Conjuntos")).Click())
	ok(t, page.Locator(`[data-testid=symbol-popover] [data-latex="\\mathbb{R}"]`).Click())
	waitEditor(t, page, `\usepackage{amssymb}`)
	if !strings.Contains(editorText(t, page), `$\mathbb{R}$`) {
		t.Error(editorText(t, page))
	}
}

func TestS07_CA2_CA3_ModeloFracaoENumerada(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+End")
	ok(t, page.GetByTestId("tb-equation").Click())
	ok(t, page.GetByTestId("eq-tpl-frac").Click())
	ok(t, expect.Locator(page.GetByTestId("eq-input")).ToHaveValue(`\frac{a}{b}`))
	ok(t, expect.Locator(page.Locator("[data-testid=eq-preview] .katex")).ToBeVisible())
	ok(t, page.GetByTestId("eq-label").Fill("razao"))
	ok(t, expect.Locator(page.GetByTestId("eq-latex")).ToContainText(`\label{eq:razao}`))
	ok(t, page.GetByTestId("eq-insert").Click())
	ok(t, expect.Locator(page.GetByTestId("equation-dialog")).ToHaveCount(0))
	if txt := editorText(t, page); !strings.Contains(txt, "\\begin{equation}\n  \\frac{a}{b}\n  \\label{eq:razao}\n\\end{equation}") {
		t.Fatal(txt)
	}
}

func TestS07_CA4_FormulaInvalida(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("tb-equation").Click())
	ok(t, page.GetByTestId("eq-input").Fill(`\frac{a}{`))
	ok(t, expect.Locator(page.GetByTestId("eq-error")).ToContainText("erro"))
	ok(t, expect.Locator(page.GetByTestId("eq-insert")).ToBeDisabled())
	ok(t, page.GetByTestId("eq-input").Fill(`\frac{a}{b}`))
	ok(t, expect.Locator(page.GetByTestId("eq-insert")).ToBeEnabled())
}

func TestS07_CA5_VariasLinhasEInline(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("tb-equation").Click())
	ok(t, page.GetByTestId("eq-mode-align").Click())
	ok(t, page.GetByTestId("eq-input").Fill("y = a\nz = b"))
	ok(t, expect.Locator(page.GetByTestId("eq-latex")).ToContainText("y &= a \\\\"))
	ok(t, expect.Locator(page.GetByTestId("eq-latex")).ToContainText("z &= b"))
	ok(t, page.GetByTestId("eq-mode-inline").Click())
	ok(t, expect.Locator(page.GetByTestId("eq-label")).ToBeHidden())
	ok(t, page.GetByTestId("eq-input").Fill("a^2"))
	ok(t, page.GetByTestId("eq-insert").Click())
	waitEditor(t, page, "$a^2$")
}
