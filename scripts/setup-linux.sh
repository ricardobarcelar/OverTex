#!/usr/bin/env bash
# Dependências de sistema do OverTex (Linux Mint 21 / Ubuntu 22.04+). Requer sudo.
# Não usa npm/Node: a interface é JS puro com bibliotecas já em frontend/vendor.
set -euo pipefail

WEBKIT=libwebkit2gtk-4.0-dev
apt-cache show "$WEBKIT" >/dev/null 2>&1 || WEBKIT=libwebkit2gtk-4.1-dev

sudo apt-get update
sudo apt-get install -y \
  build-essential pkg-config libgtk-3-dev "$WEBKIT" \
  latexmk biber \
  texlive-latex-recommended texlive-latex-extra texlive-fonts-recommended \
  texlive-lang-portuguese texlive-publishers texlive-bibtex-extra texlive-science \
  texlive-xetex texlive-luatex

# Go em user-space, se faltar
if ! command -v go >/dev/null && [ ! -x "$HOME/.local/go/bin/go" ]; then
  V=$(curl -s 'https://go.dev/dl/?mode=json' | python3 -c 'import json,sys;print(json.load(sys.stdin)[0]["version"])')
  mkdir -p "$HOME/.local"
  curl -sSL "https://go.dev/dl/$V.linux-amd64.tar.gz" | tar -C "$HOME/.local" -xz
fi

echo
echo "OK. Adicione ao ~/.zshrc:  export PATH=\"\$HOME/.local/go/bin:\$PATH\""
echo "Depois: make run"
