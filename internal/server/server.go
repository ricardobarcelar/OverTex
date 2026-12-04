// Package server monta o HTTP de desenvolvimento/teste: interface estática,
// API (espelho dos bindings Wails) e arquivos dos projetos. Ver D-006.
package server

import (
	"io/fs"
	"net/http"

	"overtex/internal/core"
)

// New devolve o handler: /api/*, /files/* e a interface (web) no resto.
func New(svc *core.Service, web fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", core.APIHandler(svc))
	mux.Handle("/files/", core.FilesHandler(svc))
	static := http.FileServerFS(web)
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store") // dev: sempre a versão do disco
		static.ServeHTTP(w, r)
	}))
	return mux
}
