#!/bin/bash
# pre-pull-request-check: read-only readiness check before opening a pull request. Go backend + web for Quiz Battle.
# Usage: check.sh [--base <ref>] [--skip-tests] [--no-fetch] [--max-lines N]
# Exit: 0 = no FAIL (WARNs allowed), 1 = at least one FAIL, 2 = cannot run (not a git repo, no base).
set -uo pipefail
base=""; skip_tests=0; fetch=1; max_lines=${PRE_PR_MAX_LINES:-400}
while [ $# -gt 0 ]; do
  case "$1" in
    --base) base=$2; shift ;; --skip-tests) skip_tests=1 ;; --no-fetch) fetch=0 ;;
    --max-lines) max_lines=$2; shift ;; -h|--help) sed -n '2,4p' "$0"; exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac; shift
done
root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "pre-pull-request-check: not inside a git repository" >&2; exit 2; }
cd "$root" || exit 2

rows=(); fails=0; warns=0
add() { rows+=("$1|$2|$3"); case "$1" in FAIL) fails=$((fails+1)) ;; WARN) warns=$((warns+1)) ;; esac; }

# ---- Base branch ----
if [ -z "$base" ]; then
  base=$(git symbolic-ref -q --short refs/remotes/origin/HEAD 2>/dev/null || true)
  if [ -z "$base" ]; then
    for b in origin/main origin/master main master; do
      git rev-parse -q --verify "$b^{commit}" >/dev/null && { base=$b; break; }; done
  fi
fi
[ -n "$base" ] && git rev-parse -q --verify "$base^{commit}" >/dev/null || { echo "pre-pull-request-check: cannot determine the base branch; pass --base <ref>" >&2; exit 2; }
if [ $fetch -eq 1 ] && [[ "$base" == */* ]] && git remote | grep -qx "${base%%/*}"; then
  git fetch -q "${base%%/*}" "${base#*/}" 2>/dev/null || add WARN "fetch" "could not fetch $base; using the local ref"
fi
branch=$(git branch --show-current); mb=$(git merge-base "$base" HEAD)
ahead=$(git rev-list --no-merges --count "$mb..HEAD")
[ "$ahead" -gt 0 ] && add PASS "commits" "$ahead commit(s) on '${branch:-HEAD}' ahead of $base" || add FAIL "commits" "no commits ahead of $base"

# ---- Working tree ----
dirty=$(git status --porcelain --untracked-files=no | wc -l | tr -d ' ')
untracked=$(git status --porcelain | grep -c '^??' || true)
if [ "$dirty" -gt 0 ]; then add FAIL "working tree" "$dirty uncommitted change(s); commit or stash them"
elif [ "$untracked" -gt 0 ]; then add WARN "working tree" "$untracked untracked file(s); forgotten in the commit?"
else add PASS "working tree" "clean"; fi

# ---- Up to date & conflicts ----
behind=$(git rev-list --count "HEAD..$base")
[ "$behind" -eq 0 ] && add PASS "up to date" "contains latest $base" || add FAIL "up to date" "$behind commit(s) behind $base; rebase first"
if git merge-tree --write-tree --quiet "$base" HEAD >/dev/null 2>&1; then add PASS "conflicts" "merges cleanly into $base"
else
  rc=$?; [ $rc -eq 1 ] && add FAIL "conflicts" "conflicts with $base" || add WARN "conflicts" "could not check (needs git ≥ 2.38)"
fi

# ---- Commit messages ----
badc=$(git log --no-merges --format='%h %s' "$mb..HEAD" | grep -Ev '^[0-9a-f]+ (feat|fix|refactor|perf|test|docs|build|ci|chore|revert)(\([a-z0-9-]+\))?!?: .{1,72}$' | cut -d' ' -f1 | tr '\n' ' ' || true)
[ -z "$badc" ] && add PASS "commit messages" "all follow the convention" || add FAIL "commit messages" "invalid: $badc"

# ---- Diff size (excluding lockfiles and generated/vendored files) ----
# (^|/|space): also matches after the tab in `git diff --numstat` lines
SKIP_RX='(^|/|[[:space:]])(package-lock\.json|pnpm-lock\.yaml|yarn\.lock|bun\.lockb?|go\.sum|Cargo\.lock|poetry\.lock|uv\.lock|composer\.lock|Gemfile\.lock|Podfile\.lock)$|\.min\.(js|css)$|\.snap$|\.(pb|gen|generated)\.|_pb2\.py$|(^|/|[[:space:]])(dist|build|vendor|node_modules|generated)/'
lines=$(git diff --numstat "$mb" HEAD | grep -Ev "$SKIP_RX" | awk '$1!="-"{s+=$1+$2} END{print s+0}')
files=$(git diff --name-only "$mb" HEAD | wc -l | tr -d ' ')
[ "$lines" -le "$max_lines" ] && add PASS "diff size" "$lines changed lines in $files file(s)" || add WARN "diff size" "$lines changed lines (> $max_lines); consider splitting into stacked PRs"

# ---- Added lines: secrets, debug output, untracked TODOs ----
added=$(git diff -U0 "$mb" HEAD | awk '/^\+\+\+ b\//{f=substr($0,7); next} /^\+[^+]/{print f "\t" substr($0,2)}')
SECRET_RX='(sk-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{36}|xox[baprs]-[A-Za-z0-9-]{10,}|-----BEGIN [A-Z ]*PRIVATE KEY|(password|passwd|secret|api_?key|token)[[:space:]]*[:=][[:space:]]*["'"'"'][^"'"'"'[:space:]]{8,})'
# In .sql files :'name' is a psql variable, not a value. Elsewhere (password:'abc' in JS) it is a real string.
PSQL_VAR="/^[^[:space:]]*\\.sql[[:space:]]/s/:'[A-Za-z_][A-Za-z0-9_]*'//g"
sec=$(printf '%s\n' "$added" | sed -E "$PSQL_VAR" | grep -Ei "$SECRET_RX" | grep -Eiv 'example|placeholder|dummy|changeme|xxx|<[a-z_-]+>' | cut -f1 | sort -u)
[ -z "$sec" ] && add PASS "secrets" "none found in added lines" || add FAIL "secrets" "possible secret in: $(echo $sec | tr '\n' ' ')(remove it and rotate it)"
DEBUG_RX='console\.(log|debug)\(|\bdebugger;|fmt\.Print(ln|f)?\(|System\.out\.print|binding\.pry|\bbyebug\b|\bdd\(|var_dump\(|pdb\.set_trace|\bbreakpoint\(\)|\bdbg!\('
dbg=$(printf '%s\n' "$added" | grep -E "$DEBUG_RX" | cut -f1 | sort -u)
[ -z "$dbg" ] && add PASS "debug output" "none" || add WARN "debug output" "debug statements in: $(echo $dbg | tr '\n' ' ')"
todo=$(printf '%s\n' "$added" | grep -E '\b(TODO|FIXME|XXX|HACK)\b' | grep -Ev '\b(TODO|FIXME|XXX|HACK)\(([A-Z][A-Z0-9]+-[0-9]+|#[0-9]+)\)' | cut -f1 | sort -u)
[ -z "$todo" ] && add PASS "TODOs" "all tracked (TODO(KEY-123))" || add WARN "TODOs" "untracked TODO/FIXME in: $(echo $todo | tr '\n' ' ')"

# ---- Tests & docs accompany the change ----
changed=$(git diff --name-only "$mb" HEAD)
TEST_RX='(^|/)(tests?|__tests__|specs?|e2e|integration)/|(_test|\.test|\.spec|_spec|Test|Tests|IT)\.[A-Za-z0-9]+$|(^|/)test_[^/]+$'
DOC_RX='\.(md|mdx|rst|adoc|txt)$|(^|/)docs?/|CHANGELOG'
code=$(printf '%s\n' "$changed" | grep -Ev "$TEST_RX|$DOC_RX|$SKIP_RX" | grep -Ev '(^|/)\.|\.(json|ya?ml|toml|ini|lock|svg|png|jpe?g|gif)$' | grep -c . || true)
tests=$(printf '%s\n' "$changed" | grep -Ec "$TEST_RX" || true)
if [ "$code" -eq 0 ]; then add PASS "tests changed" "no code changes"
elif [ "$tests" -gt 0 ]; then add PASS "tests changed" "$tests test file(s) for $code code file(s)"
else add WARN "tests changed" "$code code file(s) changed but no test files; is the behavior covered?"; fi
API_RX='\.(proto|graphql|gql|sql)$|(^|/)(openapi|swagger|asyncapi)[^/]*$|(^|/)(migrations?|api|routes?|controllers?|handlers?)/'
api=$(printf '%s\n' "$changed" | grep -Ec "$API_RX" || true); docs=$(printf '%s\n' "$changed" | grep -Ec "$DOC_RX" || true)
if [ "$api" -gt 0 ] && [ "$docs" -eq 0 ]; then add WARN "docs" "$api API/schema file(s) changed but no docs/CHANGELOG update"
else add PASS "docs" "$([ "$api" -gt 0 ] && echo "API changes documented" || echo "no API/schema changes")"; fi

# ---- Build & tests (slowest, last) ----
gate() { # name, dir, command...
  local name=$1 d=$2 out; shift 2
  if out=$(cd "$d" && "$@" 2>&1); then add PASS "$name" "$*"
  else add FAIL "$name" "$* failed: $(printf '%s' "$out" | tail -3 | tr '\n|' '  ')"; fi
}
if [ -f backend/go.mod ]; then
  gate "go build" backend go build ./...
  gate "go vet" backend go vet ./...
  [ $skip_tests -eq 1 ] && add SKIP "go test" "--skip-tests" || gate "go test" backend go test -race ./...
else add SKIP "backend" "no backend/go.mod yet"; fi
for d in web; do
  [ -f "$d/package.json" ] || { add SKIP "$d" "no package.json yet"; continue; }
  for t in lint build test; do
    grep -Eq "\"$t\"[[:space:]]*:" "$d/package.json" || { add SKIP "$d $t" "no script"; continue; }
    [ $t = test ] && [ $skip_tests -eq 1 ] && { add SKIP "$d test" "--skip-tests"; continue; }
    gate "$d $t" "$d" env CI=1 npm run "$t"
  done
done

# ---- Report ----
echo "pre-pull-request-check: ${branch:-HEAD} → $base"
for r in "${rows[@]}"; do IFS='|' read -r st name detail <<<"$r"; printf '  %-4s  %-16s %s\n' "$st" "$name" "$detail"; done
if [ $fails -gt 0 ]; then echo "NOT READY: $fails FAIL, $warns WARN"; exit 1; fi
echo "READY: 0 FAIL, $warns WARN$([ $warns -gt 0 ] && echo ' (review the warnings in the PR description)')"
exit 0
