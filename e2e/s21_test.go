//go:build e2e

package e2e

import (
	"os/exec"
	"testing"
)

// S21 CA2: sem pandoc, exportar mostra o botão para instalar.
func TestS21_CA2_SemPandocOfereceInstalar(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err == nil {
		t.Skip("pandoc instalado")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("export-word").Click())
	ok(t, expect.Locator(page.GetByTestId("toast-action")).ToHaveText("Instalar pandoc"))
}
