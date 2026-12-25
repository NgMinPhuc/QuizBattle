#!/bin/bash
# After editing a file: format and check it. exit 2 so the agent fixes it right away.
. "$(dirname "$0")/shared-functions.sh"
f=$(field .tool_input.file_path)
[ -f "$f" ] || exit 0
case "$f" in
  *.go)
    out=$(gofmt -w "$f" 2>&1) || { echo "gofmt: $out" >&2; exit 2; }
    out=$(cd "$(dirname "$f")" && go vet . 2>&1) || { echo "go vet: $out" >&2; exit 2; } ;;
  *.sh)
    out=$(bash -n "$f" 2>&1) || { echo "bash -n: $out" >&2; exit 2; } ;;
  "$ROOT"/web/*.ts|"$ROOT"/web/*.tsx|"$ROOT"/web/*.css)
    d=$(dirname "$f")
    while [ "$d" != "$ROOT" ] && [ ! -x "$d/node_modules/.bin/prettier" ]; do d=$(dirname "$d"); done
    [ -x "$d/node_modules/.bin/prettier" ] && "$d/node_modules/.bin/prettier" --write "$f" >/dev/null 2>&1 ;;
esac
exit 0
