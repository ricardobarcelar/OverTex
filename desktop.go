package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"overtex/internal/core"
)

// Desktop expõe ao JS o que só existe no app desktop: diálogos nativos (S14, S15).
type Desktop struct {
	ctx context.Context
	svc *core.Service
}

func (d *Desktop) startup(ctx context.Context) {
	d.ctx = ctx
	enableSpellcheck()
}

// PickFolder abre o diálogo nativo de pasta; "" se cancelado.
func (d *Desktop) PickFolder(title string) (string, error) {
	if title == "" {
		title = "Escolha a pasta do template"
	}
	return runtime.OpenDirectoryDialog(d.ctx, runtime.OpenDialogOptions{Title: title, CanCreateDirectories: true})
}

// PickBib abre o diálogo nativo para escolher um .bib (S22); "" se cancelado.
func (d *Desktop) PickBib() (string, error) {
	return runtime.OpenFileDialog(d.ctx, runtime.OpenDialogOptions{
		Title:   "Escolha o .bib exportado pelo Zotero/Mendeley",
		Filters: []runtime.FileFilter{{DisplayName: "BibTeX (*.bib)", Pattern: "*.bib"}},
	})
}

// PasteImage grava a imagem da área de transferência no projeto (S23) e
// devolve o caminho relativo; "" se não há imagem.
func (d *Desktop) PasteImage(project string) (string, error) {
	data := clipboardImage()
	if len(data) == 0 {
		return "", nil
	}
	return d.svc.UploadImage(project, core.PastedImageName(time.Now()), data)
}

// SavePDF pergunta onde salvar e copia o PDF compilado; "" se cancelado.
func (d *Desktop) SavePDF(project string) (string, error) {
	src, name, err := core.PDFPath(d.svc, project)
	if err != nil {
		return "", err
	}
	dst, err := runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{
		Title:           "Salvar PDF",
		DefaultFilename: name,
		Filters:         []runtime.FileFilter{{DisplayName: "PDF (*.pdf)", Pattern: "*.pdf"}},
	})
	if err != nil || dst == "" {
		return "", err
	}
	return dst, copyFile(src, dst)
}

// SaveFile pergunta onde salvar um arquivo gerado do projeto (ex.: build/x.docx).
func (d *Desktop) SaveFile(project, rel string) (string, error) {
	src, name, err := core.ProjectFilePath(d.svc, project, rel)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(name)
	dst, err := runtime.SaveFileDialog(d.ctx, runtime.SaveDialogOptions{
		Title:           "Salvar arquivo",
		DefaultFilename: name,
		Filters:         []runtime.FileFilter{{DisplayName: strings.ToUpper(strings.TrimPrefix(ext, ".")) + " (*" + ext + ")", Pattern: "*" + ext}},
	})
	if err != nil || dst == "" {
		return "", err
	}
	return dst, copyFile(src, dst)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
