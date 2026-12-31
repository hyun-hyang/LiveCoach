#!/bin/zsh
set -eu
cd -- "$(dirname "$0")"
export PATH="$PWD/bin:/opt/homebrew/bin:$HOME/.pyenv/shims:/usr/local/bin:$PATH"
exec /usr/bin/caffeinate -i python3 start.py --receive
