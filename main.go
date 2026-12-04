// OverTex — editor LaTeX desktop para quem não é TeXpert.
package main

import (
	"context"
	"embed"
	"io/fs"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

	"overtex/internal/core"
)

// Interface em JS puro, sem etapa de build (D-009).
//
//go:embed frontend/index.html frontend/src frontend/vendor
var assets embed.FS

// Ícone da janela no Linux (gerado por go run ./tools/pack icon).
//
//go:embed assets/icon.png
var appIcon []byte

func main() {
	svc, err := core.New(core.DefaultRoot())
	if err != nil {
		log.Fatal(err)
	}
	desk := &Desktop{svc: svc}
	web, err := fs.Sub(assets, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	err = wails.Run(&options.App{
		Title:     "OverTex",
		Width:     1440,
		Height:    900,
		MinWidth:  960,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets:  web,
			Handler: core.FilesHandler(svc), // /files/<projeto>/<caminho>
		},
		BackgroundColour: &options.RGBA{R: 29, G: 32, B: 38, A: 1},
		Bind:             []interface{}{svc, desk},
		OnStartup:        func(ctx context.Context) { desk.startup(ctx) },
		// arrastar pasta: o JS recebe os caminhos em "wails:file-drop" (S14)
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		// ProgramName = classe da janela, casa com overtex.desktop (S28)
		Linux: &linux.Options{Icon: appIcon, ProgramName: "overtex"},
	})
	if err != nil {
		log.Fatal(err)
	}
}
