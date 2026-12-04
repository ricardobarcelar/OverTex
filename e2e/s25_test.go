//go:build e2e

package e2e

import (
	"strings"
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

func outlineItem(page pw.Page, title string) pw.Locator {
	return page.GetByTestId("outline-item").Filter(pwHasText(title)).First()
}

// S25 CA1: arrastar seção no sumário move o texto.
func TestS25_CA1_ArrastarSecao(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-outline").Click())
	ok(t, outlineItem(page, "Organização do trabalho").DragTo(outlineItem(page, "Objetivos")))
	ok(t, page.GetByTestId("outline-item").Filter(pwHasText("Introdução")).First().Click())
	waitEditor(t, page, "Descreva como o texto está organizado.\n\n\\section{Objetivos}")
	labels, err := page.GetByTestId("outline-item").AllTextContents()
	ok(t, err)
	all := strings.Join(labels, "|")
	if strings.Index(all, "Organização do trabalho") > strings.Index(all, "Objetivos") {
		t.Fatal(all)
	}
}

// S25 CA2: capítulo em arquivo próprio troca a ordem dos \input.
func TestS25_CA2_ArrastarCapitulo(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("tab-outline").Click())
	ok(t, outlineItem(page, "Conclusão").DragTo(outlineItem(page, "Introdução")))
	ok(t, expect.Locator(page.GetByTestId("outline-item").First()).ToContainText("Conclusão"))
}
