// Devserver: roda o OverTex no navegador (sem webkit/Wails), lendo a
// interface direto do disco — editar JS/CSS e recarregar a página.
// Também é a base dos testes e2e.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"overtex/internal/core"
	"overtex/internal/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "endereço")
	root := flag.String("root", core.DefaultRoot(), "pasta dos projetos")
	web := flag.String("web", "frontend", "pasta da interface")
	flag.Parse()

	svc, err := core.New(*root)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("OverTex em http://%s (projetos: %s)", *addr, *root)
	log.Fatal(http.ListenAndServe(*addr, server.New(svc, os.DirFS(*web))))
}
