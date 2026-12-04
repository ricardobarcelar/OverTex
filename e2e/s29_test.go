//go:build e2e

package e2e

import (
	"path/filepath"
	"testing"
)

// S29 CA1: pasta de backup configurada; "Fazer backup agora" grava o zip.
func TestS29_CA1_BackupPasta(t *testing.T) {
	folder := t.TempDir()
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("history").Click())
	ok(t, page.GetByTestId("backup").Click())
	ok(t, page.GetByTestId("backup-folder").Fill(folder))
	ok(t, page.GetByTestId("backup-now").Click())
	ok(t, expect.Locator(page.GetByTestId("backup-status")).ToContainText("Último backup"))
	if m, _ := filepath.Glob(filepath.Join(folder, "*.zip")); len(m) != 1 {
		t.Fatalf("zips: %v", m)
	}
	ok(t, page.GetByTestId("backup-off").Click())
	ok(t, expect.Locator(page.GetByTestId("backup-status")).ToHaveText("Backup desligado."))
}
