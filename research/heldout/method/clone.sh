#!/bin/bash
# usage: clone.sh owner/name destroot
r=$1; d=$2/${r/\//__}
[ -d "$d/.git" ] && exit 0
mkdir -p "$d" && cd "$d" || exit 1
git init -q && git remote add origin "https://github.com/$r.git" && git config core.sparseCheckout true && git sparse-checkout set --no-cone '*.go' '**/go.mod' 2>/dev/null
GIT_TERMINAL_PROMPT=0 git fetch -q --depth 1 --filter=blob:none origin HEAD && git checkout -q FETCH_HEAD && echo "$r $(git rev-parse HEAD)" || echo "FAIL $r"
