#!/bin/zsh
set -eu
cd -- "${0:A:h}"
export PATH="$PWD/bin:/opt/homebrew/bin:$HOME/.pyenv/shims:/usr/local/bin:$PATH"
exec python3 start.py
