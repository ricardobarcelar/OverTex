package core

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
)

// FilesHandler serve /files/<projeto>/<caminho> (PDF, imagens).
// Usado pelo AssetServer do Wails e pelo devserver.
func FilesHandler(s *Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/files/")
		project, rel, ok := strings.Cut(rest, "/")
		if !ok {
			http.NotFound(w, r)
			return
		}
		p, err := s.Resolve(project, rel)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, p)
	})
}

// APIHandler expõe cada método exportado de *Service em POST /api/<Metodo>.
// Corpo: array JSON com os argumentos. Resposta: JSON do 1º retorno ou
// {"error": "..."} com status 400. Espelha os bindings do Wails.
func APIHandler(s *Service) http.Handler {
	v := reflect.ValueOf(s)
	errType := reflect.TypeOf((*error)(nil)).Elem()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/api/")
		m := v.MethodByName(name)
		if r.Method != http.MethodPost || !m.IsValid() || name == "Resolve" {
			http.NotFound(w, r)
			return
		}
		fail := func(err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		}
		body, _ := io.ReadAll(r.Body)
		var raw []json.RawMessage
		if len(strings.TrimSpace(string(body))) > 0 {
			if err := json.Unmarshal(body, &raw); err != nil {
				fail(fmt.Errorf("argumentos inválidos: %w", err))
				return
			}
		}
		t := m.Type()
		if len(raw) != t.NumIn() {
			fail(fmt.Errorf("%s espera %d argumentos", name, t.NumIn()))
			return
		}
		args := make([]reflect.Value, t.NumIn())
		for i := range args {
			p := reflect.New(t.In(i))
			if err := json.Unmarshal(raw[i], p.Interface()); err != nil {
				fail(fmt.Errorf("argumento %d: %w", i, err))
				return
			}
			args[i] = p.Elem()
		}
		outs := m.Call(args)
		var result any
		for _, o := range outs {
			if o.Type().Implements(errType) {
				if !o.IsNil() {
					fail(o.Interface().(error))
					return
				}
				continue
			}
			result = o.Interface()
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}
