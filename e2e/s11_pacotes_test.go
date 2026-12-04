//go:build e2e

package e2e

import (
	"strings"
	"testing"
)

func TestS11_CA1_CA2_CA3_CA4_CA5_RecursosDoDocumento(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("packages").Click())
	ok(t, expect.Locator(page.GetByTestId("pkg-dialog")).ToBeVisible())
	// CA2: amssymb vem em \usepackage{amsmath,amssymb}
	ok(t, expect.Locator(page.GetByTestId("pkg-amssymb")).ToBeChecked())
	ok(t, expect.Locator(page.GetByTestId("pkg-siunitx")).Not().ToBeChecked())

	// CA1
	ok(t, page.GetByTestId("pkg-siunitx").Check())
	waitEditor(t, page, "\\usepackage{siunitx}\n\\begin{document}")
	// CA3
	ok(t, page.GetByTestId("pkg-amssymb").Uncheck())
	waitEditor(t, page, "\\usepackage{amsmath}\n")
	if strings.Contains(editorText(t, page), "amssymb") {
		t.Error("amssymb não removido")
	}
	// CA5
	_, err := page.GetByTestId("pkg-opt-hyperref").SelectOption(selectValue("colorlinks"))
	ok(t, err)
	waitEditor(t, page, "\\usepackage[colorlinks]{hyperref}")
	// CA4
	ok(t, page.GetByTestId("pkg-natbib").Check())
	ok(t, page.GetByTestId("pkg-biblatex").Check())
	ok(t, expect.Locator(page.GetByTestId("pkg-warnings")).ToContainText("natbib"))
}
