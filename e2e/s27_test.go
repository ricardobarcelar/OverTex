//go:build e2e

package e2e

import (
	"os/exec"
	"testing"
)

func hasCmd(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// S27 CA1/CA2: comentário gera \todo + todonotes; aba lista e Resolver remove.
func TestS27_CA1_CA2_Comentarios(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	insertBeforeEnd(t, page, "Frase a revisar. ")
	ok(t, page.GetByTestId("tb-comment").Click())
	ok(t, page.GetByTestId("comment-text").Fill("citar a fonte"))
	ok(t, page.GetByTestId("comment-insert").Click())
	waitEditor(t, page, `Frase a revisar. \todo{citar a fonte}`)
	waitEditor(t, page, `\usepackage{todonotes}`)
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo"))

	ok(t, page.GetByTestId("tab-comments").Click())
	item := page.GetByTestId("comment-item").Filter(pwHasText("citar a fonte"))
	ok(t, expect.Locator(item).ToHaveCount(1))
	ok(t, item.GetByTestId("comment-resolve").Click())
	ok(t, expect.Locator(item).ToHaveCount(0))
	waitEditorNot(t, page, `\todo{citar a fonte}`)
}

// S27: sem latexdiff, o botão do histórico explica o que falta.
func TestS27_CA3_DiffPDFSemFerramenta(t *testing.T) {
	if hasCmd("latexdiff") {
		t.Skip("latexdiff instalado: CA3 coberto em internal/core")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("history").Click())
	ok(t, page.GetByTestId("diff-pdf").Click())
	ok(t, expect.Locator(page.Locator(".toast-error")).ToContainText("latexdiff"))
}
