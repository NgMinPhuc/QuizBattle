#!/usr/bin/env bash
# Publishes one message to the test environment. Start it with `make test-up`.
set -euo pipefail
cd "$(dirname "$0")/.."
. deploy/test.env

reply=$(curl -fsS -m 10 -X POST "http://127.0.0.1:$CENTRIFUGO_PORT/api/publish" \
  -H "X-API-Key: $CENTRIFUGO_API_KEY" -H 'Content-Type: application/json' \
  -d '{"channel":"quiz:room.check","data":{"text":"check"}}')

# Centrifugo answers HTTP 200 even when it fails, so read the body.
case $reply in
  *'"error"'*) echo "publish failed: $reply" >&2; exit 1 ;;
  *'"offset"'*) echo "publish ok" ;;
  *) echo "unexpected reply: $reply" >&2; exit 1 ;;
esac
