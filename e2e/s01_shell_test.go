//go:build e2e

package e2e

import (
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

func TestS01_CA1_HomeMostraProjetosENovo(t *testing.T) {
	page := newPage(t)
	ok(t, goTo(page, "/"))
	ok(t, expect.Locator(page.GetByTestId("new-project")).ToBeVisible())
	ok(t, expect.Locator(page.GetByText("Meus projetos")).ToBeVisible())
}

func TestS01_CA2_ProjetoMostraPaineis(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	for _, id := range []string{"tab-outline", "tab-files", "editor", "pdf-pane"} {
		ok(t, expect.Locator(page.GetByTestId(id)).ToBeVisible())
	}
}

func TestS01_CA3_TemaPersiste(t *testing.T) {
	page := newPage(t)
	ok(t, goTo(page, "/"))
	html := page.Locator("html")
	before, err := html.GetAttribute("data-theme")
	ok(t, err)
	after := "dark"
	if before == "dark" {
		after = "light"
	}
	ok(t, page.GetByTestId("theme-toggle").Click())
	ok(t, expect.Locator(html).ToHaveAttribute("data-theme", after))
	_, err = page.Reload()
	ok(t, err)
	ok(t, expect.Locator(html).ToHaveAttribute("data-theme", after))
}

func TestS01_CA4_DivisorMudaLargura(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "abntex2")
	side := page.GetByTestId("sidebar")
	b0, err := side.BoundingBox()
	ok(t, err)
	sp, err := page.GetByTestId("splitter-left").BoundingBox()
	ok(t, err)
	m := page.Mouse()
	ok(t, m.Move(sp.X+sp.Width/2, sp.Y+200))
	ok(t, m.Down())
	ok(t, m.Move(sp.X+100, sp.Y+200, pw.MouseMoveOptions{Steps: pw.Int(5)}))
	ok(t, m.Up())
	b1, err := side.BoundingBox()
	ok(t, err)
	if b1.Width < b0.Width+60 {
		t.Fatalf("largura %v → %v", b0.Width, b1.Width)
	}
}

func TestS01_CA5_VoltarParaLista(t *testing.T) {
	page := newPage(t)
	name := createProject(t, page, "abntex2")
	ok(t, page.GetByRole("button", pw.PageGetByRoleOptions{Name: "Voltar aos projetos"}).Click())
	ok(t, expect.Locator(page.GetByTestId("project-card").Filter(pw.LocatorFilterOptions{HasText: name})).ToBeVisible())
}
