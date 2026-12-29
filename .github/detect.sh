#!/usr/bin/env bash
# Prints which parts of the project exist, as GitHub job outputs. Jobs for missing parts are skipped.
# Usage: detect.sh <repo is private: true|false> <actor>
set -euo pipefail
private=${1:?} actor=${2:?}
files=$(git ls-files)

has() { grep -Eq "$1" <<<"$files" && echo true || echo false; }
json() { jq -Rnc '[inputs | select(. != "")]'; }

backend=$(has '^backend/go\.mod$')
web=$(has '^web/package\.json$')
integration=$(git grep -qE '^//go:build integration$' -- 'backend/*_test.go' && echo true || echo false)

# CodeQL is free only on public repos, and Dependabot runs may not upload its results.
languages='[]'
if [ "$private" = false ] && [ "$actor" != 'dependabot[bot]' ]; then
  languages=$({ echo actions
    [ "$backend" = false ] || echo go
    [ "$web" = false ] || echo javascript-typescript; } | json)
fi

# A Dockerfile can be written before its code; it only builds once the code exists.
dockerfiles=$({ grep -E '(^|/)Dockerfile$' <<<"$files" || true; } \
  | { [ "$backend" = true ] && cat || grep -v '^backend/' || true; } \
  | { [ "$web" = true ] && cat || grep -v '^web/' || true; } | json)

echo "backend=$backend"
echo "integration=$integration"
echo "web=$web"
echo "e2e=$(has '^web/playwright\.config\.ts$')"
echo "dockerfiles=$dockerfiles"
echo "languages=$languages"
