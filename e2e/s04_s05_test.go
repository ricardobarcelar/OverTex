//go:build e2e

package e2e

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	pw "github.com/mxschmitt/playwright-go"
)

func hasLatex() bool {
	_, err := exec.LookPath("latexmk")
	return err == nil
}

func TestS04_CA4_SemLatexAvisoAmigavel(t *testing.T) {
	if hasLatex() {
		t.Skip("LaTeX instalado")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToHaveText("LaTeX não instalado"))
	ok(t, expect.Locator(page.GetByTestId("pdf-scroll")).ToContainText("LaTeX não instalado"))
}

func TestS04_CA1_TemplateCompilaEMostraPDF(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	createProject(t, page, "abntex2")
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToContainText("Compilado", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(170_000)}))
	ok(t, expect.Locator(page.GetByTestId("pdf-page").First().Locator("canvas")).ToBeVisible())
}

func TestS04_CA2_CA3_ErroComLinhaELeva(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+Home")
	for i := 0; i < 20; i++ {
		press(t, page, "ArrowDown")
	}
	typeText(t, page, `\comandoinexistente `)
	ok(t, page.GetByTestId("compile").Click())
	prob := page.GetByTestId("problem").First()
	ok(t, expect.Locator(prob).ToContainText("Comando desconhecido", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(170_000)}))
	ok(t, prob.Click())
	ok(t, expect.Locator(page.Locator(".cm-activeLine")).ToContainText(`\comandoinexistente`))
}

// S05 CA1/CA5/CA6/CA7/CA8 pela interface.
func TestS05_AssistenteDeTabela(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "relatorio")
	openProjectFile(t, page, "main.tex")
	ok(t, page.Locator(".cm-content").Click())
	if !strings.Contains(editorText(t, page), `\usepackage{booktabs}`) {
		t.Fatal("template sem booktabs")
	}
	// remove booktabs do preâmbulo p/ testar CA7
	_, err := page.Evaluate(`() => {
		const v = window.overtexEditor, s = v.state.doc.toString(), p = '\\usepackage{booktabs}\n', i = s.indexOf(p);
		v.dispatch({ changes: { from: i, to: i + p.length } });
	}`)
	ok(t, err)
	ok(t, expect.Locator(page.GetByTestId("save-status")).ToHaveText("Salvo", pw.LocatorAssertionsToHaveTextOptions{Timeout: timeout(5000)}))

	ok(t, page.GetByTestId("outline-item").Filter(pw.LocatorFilterOptions{HasText: "Desenvolvimento"}).Click())
	press(t, page, "Control+End")
	ok(t, page.GetByTestId("tb-table").Click())
	ok(t, expect.Locator(page.GetByTestId("table-dialog")).ToBeVisible())

	// CA6: colar TSV
	ok(t, page.GetByTestId("cell-0-0").Focus())
	_, err = page.Evaluate(`() => {
		const dt = new DataTransfer();
		dt.setData('text/plain', 'Nome\tIdade\tNota\nAna\t30\t9,5\nBia\t25\t8\n');
		document.activeElement.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true }));
	}`)
	ok(t, err)
	ok(t, expect.Locator(page.GetByTestId("cell-2-0")).ToHaveValue("Bia"))
	ok(t, expect.Locator(page.GetByTestId("cell-3-0")).ToHaveCount(0))

	ok(t, page.GetByTestId("caption").Fill("Notas dos alunos"))
	ok(t, page.GetByTestId("label").Fill("notas"))
	preview := expect.Locator(page.GetByTestId("table-preview"))
	ok(t, preview.ToContainText(`\toprule`))
	ok(t, preview.ToContainText(`\textbf{Nome} & \textbf{Idade} & \textbf{Nota} \\`))
	ok(t, preview.ToContainText(`\label{tab:notas}`))

	// CA5: mesclar
	ok(t, page.GetByTestId("cell-0-0").Focus())
	ok(t, page.GetByTestId("merge-right").Click())
	ok(t, preview.ToContainText(`\multicolumn{2}`))
	ok(t, page.GetByRole("button", pw.PageGetByRoleOptions{Name: "Separar"}).Click())

	ok(t, page.GetByTestId("table-insert").Click())
	ok(t, expect.Locator(page.GetByTestId("table-dialog")).ToHaveCount(0))
	ch := editorText(t, page)
	for _, want := range []string{`\begin{table}[htbp]`, `\caption{Notas dos alunos}`, `Ana & 30 & 9,5 \\`} {
		if !strings.Contains(ch, want) {
			t.Errorf("faltou %q", want)
		}
	}

	// CA7: booktabs voltou ao preâmbulo
	ok(t, page.GetByTestId("tab-files").Click())
	ok(t, page.Locator(`[data-path="main.tex"]`).Click())
	ok(t, expect.Locator(page.GetByTestId("current-file")).ToHaveText("main.tex"))
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(editorText(t, page), `\usepackage{booktabs}`) {
		if time.Now().After(deadline) {
			t.Fatal("booktabs não reinserido")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestS05_CA2_EstiloGrade(t *testing.T) {
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("tb-table").Click())
	_, err := page.GetByTestId("style").SelectOption(pw.SelectOptionValues{Values: &[]string{"grid"}})
	ok(t, err)
	ok(t, expect.Locator(page.GetByTestId("table-preview")).ToContainText(`\hline`))
	ok(t, expect.Locator(page.GetByTestId("table-preview")).ToContainText(`{|l|c|c|}`))
}

// Painel de erros: minimizar fica minimizado ao recompilar; contador reabre.
func TestPainelErrosMinimizar(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.Locator(".cm-content").Click())
	press(t, page, "Control+Home")
	for i := 0; i < 20; i++ {
		press(t, page, "ArrowDown")
	}
	typeText(t, page, `\comandoinexistente `)
	ok(t, page.GetByTestId("compile").Click())
	panel := page.GetByTestId("problems")
	ok(t, expect.Locator(page.GetByTestId("problem").First()).ToBeVisible(pw.LocatorAssertionsToBeVisibleOptions{Timeout: timeout(170_000)}))
	ok(t, page.GetByTestId("problems-minimize").Click())
	ok(t, expect.Locator(panel).ToBeHidden())
	pill := page.GetByTestId("problems-pill")
	ok(t, expect.Locator(pill).ToContainText("erro"))
	// marca quando a 2ª compilação começa, para esperar ela terminar
	_, err := page.Evaluate(`() => {
		const el = document.querySelector('[data-testid=compile-status]');
		window.__compiling = false;
		new MutationObserver(() => { if (el.textContent.startsWith('Compilando')) window.__compiling = true; }).observe(el, { childList: true, characterData: true, subtree: true });
	}`)
	ok(t, err)
	ok(t, page.GetByTestId("compile").Click())
	_, err = page.WaitForFunction(`() => window.__compiling && document.querySelector('[data-testid=compile-status]').textContent.startsWith('Com erros')`, nil, pw.PageWaitForFunctionOptions{Timeout: timeout(170_000)})
	ok(t, err)
	ok(t, expect.Locator(panel).ToBeHidden())
	ok(t, expect.Locator(pill).ToBeVisible())
	ok(t, pill.Click())
	ok(t, expect.Locator(panel).ToBeVisible())
	ok(t, expect.Locator(pill).ToBeHidden())
	// o contador do rodapé também alterna
	ok(t, page.GetByTestId("problems-toggle").Click())
	ok(t, expect.Locator(panel).ToBeHidden())
}

// Motor escolhido aparece no rodapé (pdfLaTeX no modelo artigo).
func TestMotorNoRodape(t *testing.T) {
	if !hasLatex() {
		t.Skip("LaTeX não instalado")
	}
	page := newPage(t)
	createProject(t, page, "artigo")
	ok(t, page.GetByTestId("compile").Click())
	ok(t, expect.Locator(page.GetByTestId("compile-status")).ToContainText("pdfLaTeX", pw.LocatorAssertionsToContainTextOptions{Timeout: timeout(170_000)}))
}
