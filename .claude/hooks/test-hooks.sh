#!/bin/bash
# Tests the hooks in a temporary repo. Run: bash .claude/hooks/test-hooks.sh
SRC=$(cd "$(dirname "$0")" && pwd); R=$(mktemp -d); trap 'rm -rf "$R"' EXIT
mkdir -p "$R/.claude" "$R/backend"; cp -R "$SRC" "$R/.claude/hooks"; H="$R/.claude/hooks"
g() { git -C "$R" -c user.name=t -c user.email=t@example.com "$@"; }
g init -q -b main; ok=0; bad=0
check() { if [[ "$3" == *"$2"* ]] && { [ -n "$2" ] || [ -z "$3" ]; }; then ok=$((ok+1)); else bad=$((bad+1)); echo "FAIL: $1 -> ${3:-empty}"; fi; }
b() { check "$2" "$([ "$1" = deny ] && echo '"deny"')" "$(jq -n --arg c "$2" --arg d "$R" '{cwd:$d,tool_input:{command:$c}}' | "$H/block-dangerous-commands.sh" 2>&1)"; }
f() { check "file $2" "$([ "$1" = deny ] && echo '"deny"')" "$(jq -n --arg p "$2" '{tool_input:{file_path:$p}}' | "$H/block-secret-files.sh" 2>&1)"; }
b allow 'git commit -m "first"'
g commit -q --allow-empty -m init
for c in 'git commit -m x' 'git add . && git commit -m x' 'git -C . merge feat' 'git push origin HEAD:main' 'git push origin main' 'git push' \
  'git switch -c feat/a && git push --force' 'git switch -c feat/a && git commit --no-verify -m x' 'git reset --hard HEAD~1' 'git clean -fd' \
  'rm -rf /' 'rm -rf .' 'rm -rf .git' 'cat .env' 'cat .env.local' 'cat web/.env.production' 'grep KEY ./.env' 'source .env' '. ./.env' 'cd backend && go test ./...' \
  'docker compose down -v' 'docker volume rm x' 'psql -c "DROP TABLE users"' 'make redis <<< FLUSHALL; redis-cli FLUSHALL'; do b deny "$c"; done
for c in 'git status' 'git switch -c feat/a && git commit -m x' 'git switch -c feat/a && git push -u origin feat/a' 'go test -race ./...' 'rm -rf backend/bin' \
  'cat .env.example' 'make up' 'docker compose down' 'echo "git push origin main"' 'grep -rn "DROP TABLE" backend' $'cat > a.md <<EOF\ngit push origin main\ncat .env\nEOF'; do b allow "$c"; done
g switch -q -c dev; for c in 'git commit -m x' 'git merge feat/x' 'git push' 'git push origin dev' 'git push origin HEAD:dev'; do b deny "$c"; done
b allow 'git pull'; b allow 'git switch -c feat/dev && git push -u origin feat/dev'
g switch -q -c feat/x; b deny 'git push origin feat/x:dev'; b allow 'git commit -m x'; b allow 'git push'; b deny 'git push origin feat/x:main'
f deny /a/.env; f deny /a/.env.local; f deny /a/x.pem; f allow /a/.env.example; f allow /a/main.go
printf 'module t\n\ngo 1.23\n' > "$R/backend/go.mod"
printf 'package t\nfunc   A() int { return 1 }\n' > "$R/backend/a.go"
j() { jq -n --arg p "$1" '{tool_input:{file_path:$p}}'; }
j "$R/backend/a.go" | "$H/format-and-lint-after-edit.sh"; check gofmt 'func A() int' "$(cat "$R/backend/a.go")"
printf 'package t\nfunc B() int { return "x" }\n' > "$R/backend/b.go"; j "$R/backend/b.go" | "$H/format-and-lint-after-edit.sh" 2>/dev/null; check "go vet blocks" 2 "$?"; rm "$R/backend/b.go"
printf 'package t\nimport "testing"\nfunc TestA(t *testing.T) { if A() != 2 { t.Fatal("wrong") } }\n' > "$R/backend/a_test.go"
check "stop when tests fail" '"block"' "$(echo '{}' | "$H/run-tests-before-stop.sh")"
check "stop second time" '' "$(echo '{"stop_hook_active":true}' | "$H/run-tests-before-stop.sh")"
a() { check "agy $1 $3" "$2" "$(printf '%s' "$3" | "$H/antigravity-adapter.sh" "$1")"; }
a command '"deny"' '{"cwd":"'"$R"'","toolCall":{"args":{"CommandLine":"cat .env"}}}'
a command '"allow"' '{"cwd":"'"$R"'","toolCall":{"args":{"CommandLine":"make up"}}}'
a file '"deny"' '{"toolCall":{"args":{"Path":"/a/.env"}}}'
a file '"allow"' '{"toolCall":{"args":{"Path":"/a/main.go"}}}'
a stop '"continue"' '{"continuationActive":false}'
sed -i.bak 's/!= 2/!= 1/' "$R/backend/a_test.go"
check "stop when tests pass" '' "$(echo '{}' | "$H/run-tests-before-stop.sh")"
a stop '"stop"' '{"continuationActive":false}'
echo "Passed $ok, failed $bad"; [ "$bad" = 0 ]
