// Comando pack gera os instaladores do OverTex (S28), só com Go:
//
//	go run ./tools/pack icon                      # assets/icon.png (ícone da janela)
//	go run ./tools/pack deb -bin build/bin/overtex -version 0.4.0 [-webkit41]
//	go run ./tools/pack windows -version 0.4.0
//
// Saída em dist/.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "uso: pack icon|deb|windows [opções]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	version := fs.String("version", "0.4.0", "versão do pacote")
	out := fs.String("out", "dist", "pasta de saída")
	bin := fs.String("bin", "build/bin/overtex", "binário Linux (deb)")
	webkit41 := fs.Bool("webkit41", false, "binário usa webkit2gtk-4.1 (deb)")
	arch := fs.String("arch", "amd64", "arquitetura")
	_ = fs.Parse(os.Args[2:])

	var path string
	var err error
	switch os.Args[1] {
	case "icon":
		path = filepath.Join("assets", "icon.png")
		if err = os.MkdirAll("assets", 0o755); err == nil {
			err = os.WriteFile(path, LogoPNG(512), 0o644)
		}
	case "deb":
		path, err = BuildDeb(DebOptions{Binary: *bin, Version: *version, Arch: *arch, Webkit41: *webkit41, OutDir: *out})
	case "windows":
		var paths []string
		paths, err = BuildWindows(WinOptions{Version: *version, Arch: *arch, OutDir: *out, Root: "."})
		for _, p := range paths {
			fmt.Println(p)
		}
	default:
		err = fmt.Errorf("comando desconhecido %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	if path != "" {
		fmt.Println(path)
	}
}
