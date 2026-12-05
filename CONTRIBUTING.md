# Como contribuir com o OverTex

Obrigado pelo interesse! O OverTex é um editor LaTeX para quem **não** é especialista
em LaTeX: toda ação na interface deve gerar LaTeX correto e convencional, sem exigir
que a pessoa digite comandos.

## Fluxo

1. Faça um **fork** do repositório e crie um ramo: `git checkout -b minha-melhoria`.
2. Faça a mudança com testes (veja abaixo).
3. Rode `make check` (ou pelo menos `make test`).
4. Abra um **Pull Request** explicando o problema e a solução (prints ajudam em mudanças de interface).
5. O GitHub roda os testes automaticamente; o autor revisa e decide se aceita.

Mudanças grandes (nova funcionalidade, nova biblioteca, mudança de arquitetura):
abra antes uma *issue* para combinar a ideia.

## Ambiente (Linux)

```bash
./scripts/setup-linux.sh   # webkit, GTK, TeX Live, latexmk, biber; Go se faltar (sudo)
make run                   # compila e abre o app desktop
make web                   # interface no navegador: http://127.0.0.1:8787 (lê JS/CSS do disco)
```

Go: versão do `go.mod`. Não é preciso Node/npm.

| Comando | O que faz |
|---|---|
| `make test` | `go vet` + testes Go (rápidos) |
| `make e2e` | testes de interface com playwright-go (1ª vez baixa o Chromium) |
| `make check` | os dois |
| `make deb` / `make windows` | pacotes `.deb` e Windows em `dist/` |
| `make vendor` | regera `frontend/vendor/` (bibliotecas JS) |

## Arquitetura

- **Go + Wails v2** (`main.go`, `desktop.go`): janela desktop; os métodos exportados de
  `internal/core.Service` viram chamadas da interface (Wails no app, HTTP no `make web`).
- `internal/latex`: compilação (latexmk), escolha do motor, leitura do log.
- `internal/texpert`: explica erros do LaTeX em português e sugere correções.
- `internal/snippets`, `internal/visual`, `internal/bib`: LaTeX gerado pela interface.
- `internal/history`: versões do projeto (go-git); `internal/tools`: TinyTeX, pandoc, etc.
- `frontend/src`: interface em **JS puro** (ES modules, sem build). Toda chamada ao
  backend passa por `frontend/src/api.js`.
- `frontend/vendor`: bibliotecas JS empacotadas (CodeMirror, ProseMirror, pdf.js, KaTeX, Lucide).

## Regras do projeto

- **Sem npm/Node.** Biblioteca JS nova: adicionar em `tools/vendorjs/packages.txt` e
  `tools/vendorjs/entries/`, depois `make vendor`.
- **Interface em português (pt-BR)**; código e identificadores em inglês.
- **Lógica LaTeX fica no Go** (`internal/`), não no frontend.
- JS: ES modules, imports relativos com `.js`, tipos em JSDoc.
- Toda mudança de comportamento vem com teste: Go (`go test`) para a lógica,
  `e2e/` (playwright-go) para a interface.
- Mantenha as mudanças pequenas e focadas; uma melhoria por Pull Request.

## Licença das contribuições

O OverTex é distribuído sob a [PolyForm Noncommercial 1.0.0](LICENSE).

Ao enviar uma contribuição (Pull Request, patch ou código em *issue*), você declara que
tem o direito de enviá-la e concorda que:

1. ela fica disponível para todos sob a mesma licença do projeto; e
2. você concede a **Ricardo Barcelar** uma licença perpétua, mundial, gratuita,
   não exclusiva e irrevogável para usar, modificar, sublicenciar e distribuir a
   contribuição sob quaisquer termos, **inclusive comerciais**.

Você continua sendo autor da sua contribuição e será creditado no histórico do Git.
