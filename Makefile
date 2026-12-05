# OverTex — só Go (sem npm/Node). Go em ~/.local/go/bin.
export PATH := $(HOME)/.local/go/bin:$(PATH)

# Ubuntu 24.04+/Mint 22+ só têm webkit2gtk-4.1
TAGS := desktop,production$(shell pkg-config --exists webkit2gtk-4.0 || echo ,webkit2_41)

VERSION ?= 0.4.1

.PHONY: test e2e check web build run vendor deb windows icon

test:    ## testes Go (rápidos)
	go vet . ./internal/... ./cmd/... ./tools/...
	go vet -tags e2e ./e2e/
	go test ./internal/... ./cmd/... ./tools/pack/

e2e:     ## testes de interface (playwright-go; 1ª vez baixa Chromium)
	go test -tags e2e ./e2e/ -count=1

check: test e2e

web:     ## interface no navegador: http://127.0.0.1:8787 (lê JS/CSS do disco)
	go run ./cmd/devserver

build:   ## binário desktop: build/bin/overtex
	go build -tags $(TAGS) -ldflags "-s -w" -o build/bin/overtex .

run: build
	./build/bin/overtex

vendor:  ## regera frontend/vendor (CodeMirror, pdf.js, ícones) sem npm
	go run ./tools/vendorjs

deb: build ## pacote Linux: dist/overtex_<versão>_amd64.deb (apt instala LaTeX e dependências)
	go run ./tools/pack deb -bin build/bin/overtex -version $(VERSION) -webkit41=$(if $(findstring webkit2_41,$(TAGS)),true,false)

windows: ## Windows: dist/OverTex.exe + zip portátil (+ instalador se houver makensis)
	go run ./tools/pack windows -version $(VERSION)

icon:    ## regera assets/icon.png (ícone da janela)
	go run ./tools/pack icon
