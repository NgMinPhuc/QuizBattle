#!/bin/bash
# End of turn: if code changed and tests fail, do not stop yet. Blocks at most once per turn.
. "$(dirname "$0")/shared-functions.sh"
[ "$(field .stop_hook_active)" = true ] && exit 0
cd "$ROOT" || exit 0
changed() { git status --porcelain -uall -- "$1" 2>/dev/null | grep -Eq "$2"; }
run() { # dir, command
  local out
  out=$(cd "$1" && bash -c "$2" 2>&1) && return 0
  jq -n --arg r "Tests failed ($1: $2):
$(printf '%s' "$out" | tail -c 1500)" '{decision:"block",reason:$r}'
  exit 0
}
[ -f backend/go.mod ] && changed backend '\.(go|mod|sum|sql)"?$' && run backend "go test -race ./..."
for d in web; do
  [ -d "$d/node_modules" ] && changed "$d" '\.(ts|tsx)"?$' && \
    jq -e '.scripts.test' "$d/package.json" >/dev/null 2>&1 && run "$d" "CI=1 npm test --silent"
done
exit 0
