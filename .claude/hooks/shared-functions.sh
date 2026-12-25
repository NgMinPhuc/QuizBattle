#!/bin/bash
# Shared by all hooks. Reads JSON from stdin once.
INPUT=$(cat)
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
field() { printf '%s' "$INPUT" | jq -r "($1) // empty"; }
deny() {
  jq -n --arg r "$1" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$r}}'
  exit 0
}
