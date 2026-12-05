//go:build e2e

package e2e

import (
	"os/exec"
	"strings"
	"testing"

	pw "github.com/mxschmitt/playwright-go"
)

// S31 CA4: idioma faltando → TeXpert explica e o botão "Instalar" roda o apt
// (falso nos testes) e compila de novo.
func TestS31_CA4_InstalarIdiomaFaltando(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	if _, err := exec.LookPath("kpsewhich"); err == nil {
		if out, _ := exec.Command("kpsewhich", "italian.ldf").Output(); len(out) > 0 {
			t.Skip("italiano já instalado")
		}
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	waitEditor(t, page, `\usepackage[brazil]{babel}`)
	_, err := page.Evaluate(`() => {
		const v = window.overtexEditor, s = v.state.doc.toString(), a = '\\usepackage[brazil]{babel}', i = s.indexOf(a);
		v.dispatch({ changes: { from: i, to: i + a.length, insert: '\\usepackage[italian,brazil]{babel}' } });
	}`)
	ok(t, err)
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo", pw.LocatorAssertionsToHaveTextOptions{Timeout: timeout(5000)}))
	ok(t, page.GetByTestId("compile").Click())
	btn := page.GetByTestId("install-dep")
	ok(t, expect.Locator(btn).ToHaveText("Instalar idioma italiano", pw.LocatorAssertionsToHaveTextOptions{Timeout: timeout(170_000)}))
	ok(t, expect.Locator(page.GetByTestId("advice").First()).ToContainText("pedir sua senha"))
	ok(t, btn.Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToContainText("Instalando", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(5000)}))
	ok(t, expect.Locator(page.Locator(".toast").Filter(pw.LocatorFilterOptions{HasText: "Instalado: idioma italiano"})).ToBeVisible(pw.LocatorAssertionsToBeVisibleOptions{Timeout: timeout(10_000)}))
	elevatedMu.Lock()
	got := strings.Join(elevated, "\n")
	elevatedMu.Unlock()
	if !strings.Contains(got, "apt-get install -y texlive-lang-italian") {
		t.Errorf("apt: %q", got)
	}
}
