//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

// S22 CA1/CA2: vincular .bib externo, sincronizar e desvincular.
func TestS22_CA1_CA2_BibVinculada(t *testing.T) {
	ext := filepath.Join(t.TempDir(), "zotero.bib")
	ok(t, os.WriteFile(ext, []byte("@book{zotUm, title={Livro do Zotero}, author={Silva, A.}, year={2020}}\n"), 0o644))
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("tab-refs").Click())
	ok(t, page.GetByTestId("link-bib-open").Click())
	ok(t, page.GetByTestId("link-bib-path").Fill(ext))
	ok(t, page.GetByTestId("link-bib-ok").Click())
	ok(t, expect.Locator(page.GetByTestId("link-bib-status")).ToContainText("sincronizado"))
	ok(t, expect.Locator(page.GetByTestId("ref-list")).ToContainText("Livro do Zotero"))

	ok(t, os.WriteFile(ext, []byte("@book{zotDois, title={Outro Livro}, author={Souza, B.}, year={2021}}\n"), 0o644))
	ok(t, page.GetByTestId("link-bib-sync").Click())
	ok(t, expect.Locator(page.GetByTestId("ref-list")).ToContainText("Outro Livro"))

	ok(t, page.GetByTestId("link-bib-unlink").Click())
	ok(t, expect.Locator(page.GetByTestId("link-bib-status")).ToHaveCount(0))
}
