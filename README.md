# OverTex

Editor LaTeX desktop (Linux e Windows) para quem sabe pouco LaTeX: escreva como num editor comum,
o OverTex gera LaTeX limpo e no padrão do documento (ex.: abnTeX2).

## Baixar
Versões prontas em **[Releases](https://github.com/ricardobarcelar/OverTex/releases)**:
- **Windows 10/11:** `OverTex-<versão>-instalador.exe` (ou o zip portátil). Na 1ª vez, Preferências → Ferramentas → Instalar LaTeX.
- **Ubuntu 24.04+ / Linux Mint 22+:** `overtex_<versão>_amd64-ubuntu24.deb`
- **Ubuntu 22.04 / Linux Mint 21:** `overtex_<versão>_amd64-ubuntu22.deb`

No Linux: `sudo apt install ./overtex_*.deb` (o apt baixa o LaTeX junto).

## Desenvolvimento
Quer contribuir? Veja o [CONTRIBUTING.md](CONTRIBUTING.md).

Só Go — sem npm/Node.

### Rodar
```bash
./scripts/setup-linux.sh   # dependências (sudo): webkit, TeX Live, latexmk; Go se faltar
make run                   # compila e abre o app desktop
```
Interface no navegador (desenvolvimento): `make web` → http://127.0.0.1:8787

### Instaladores
- `make deb` → `dist/overtex_<versão>_amd64.deb`. Instalar: `sudo apt install ./dist/overtex_*.deb` (o apt baixa TeX Live, latexmk, biber, webkit…).
- `make windows` → `dist/OverTex.exe` + zip portátil (+ instalador se houver `makensis`). No Windows, o LaTeX (TinyTeX) é instalado pelo próprio OverTex em Preferências → Ferramentas.

### Testes
`make test` (Go) · `make e2e` (Playwright via playwright-go) · `make check` (tudo)

### Publicar uma versão
Mude `VERSION` no `Makefile`, faça o commit e envie a tag: `git tag -a v<versão> -m "OverTex <versão>" && git push origin main v<versão>`.
O GitHub Actions (`.github/workflows/release.yml`) testa, gera os `.deb` e o Windows e publica a release.

## Licença
[PolyForm Noncommercial 1.0.0](LICENSE) © 2026 Ricardo Barcelar.
Pode usar, copiar e modificar **sem fins comerciais**, mantendo o aviso de autoria
(`Required Notice` no [LICENSE](LICENSE)) em cópias e versões modificadas.
Uso comercial: fale com o autor.

Componentes de terceiros mantêm suas próprias licenças: bibliotecas JS em
[`frontend/vendor/licenses`](frontend/vendor/licenses), módulos Go em `go.mod`,
estilo ABNT `abnt.csl` (CC BY-SA 3.0, Citation Style Language).
