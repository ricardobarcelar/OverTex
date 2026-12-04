# OverTex

Editor LaTeX desktop (Linux) para quem sabe pouco LaTeX: escreva como num editor comum,
o OverTex gera LaTeX limpo e no padrão do documento (ex.: abnTeX2).

Só Go — sem npm/Node.

## Rodar
```bash
./scripts/setup-linux.sh   # dependências (sudo): webkit, TeX Live, latexmk; Go se faltar
make run                   # compila e abre o app desktop
```
Interface no navegador (desenvolvimento): `make web` → http://127.0.0.1:8787

## Instaladores
- `make deb` → `dist/overtex_<versão>_amd64.deb`. Instalar: `sudo apt install ./dist/overtex_*.deb` (o apt baixa TeX Live, latexmk, biber, webkit…).
- `make windows` → `dist/OverTex.exe` + zip portátil (+ instalador se houver `makensis`). No Windows, o LaTeX (TinyTeX) é instalado pelo próprio OverTex em Preferências → Ferramentas.

## Testes
`make test` (Go) · `make e2e` (Playwright via playwright-go) · `make check` (tudo)
