#!/bin/bash
# Bridge: convert Antigravity JSON to the Claude format, call the matching hook, convert the result back.
H=$(cd "$(dirname "$0")" && pwd); IN=$(cat)
conv='{cwd, stop_hook_active: .continuationActive, tool_input: {command: .toolCall.args.CommandLine, file_path: .toolCall.args.Path}}'
call() { printf '%s' "$IN" | jq -c "$conv" | "$H/$1"; }
case "$1" in
  command) s=block-dangerous-commands.sh ;; file) s=block-secret-files.sh ;;
  format) call format-and-lint-after-edit.sh >/dev/null 2>&1; echo '{}'; exit 0 ;;
  stop) out=$(call run-tests-before-stop.sh)
    [ -n "$out" ] && printf '%s' "$out" | jq -c '{decision:"continue",reason}' || echo '{"decision":"stop"}'
    exit 0 ;;
esac
# If the hook itself fails, deny: Antigravity allows by default when a hook errors
out=$(call "$s") || { echo '{"decision":"deny","reason":"Guard hook failed, see .claude/hooks/"}'; exit 0; }
[ -n "$out" ] && printf '%s' "$out" | jq -c '{decision:"deny",reason:.hookSpecificOutput.permissionDecisionReason}' || echo '{"decision":"allow"}'
