#!/bin/bash
# Before reading/editing a file: block .env, keys and certificates. Allow .env.example.
. "$(dirname "$0")/shared-functions.sh"
f=$(field '.tool_input.file_path // .tool_input.path')
name=${f##*/}
case "$name" in
  .env.example) exit 0 ;;
  .env|.env.*|*.pem|*.key|id_rsa*|id_ed25519*) deny "File holds secrets: $name. See .env.example for variable names." ;;
esac
exit 0
