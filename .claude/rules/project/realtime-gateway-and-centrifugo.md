---
description: "Read before writing or reviewing: Quiz Battle gateway, Centrifugo, channels and web/src/realtime"
trigger: model_decision
paths:
  - "backend/internal/gateway/**"
  - "backend/internal/game/**"
  - "web/src/realtime/**"
  - "deploy/centrifugo/**"
  - "deploy/docker-compose*"
---
# Quiz Battle realtime

- Messages follow `docs/technical/realtime.md`.
- In `usecase`, reach realtime through `Publisher`; never call gRPC directly.
- Issue realtime tokens only after checking the person is in the game, and only for that exact channel.
- Centrifugo returns HTTP 200 even on failure: always read the `error` field.
- A retried publish keeps the same `id`; clients drop duplicates by `id`.
- On `recovered: false`, the client calls `GET /state`.
- `allowed_origins` lists exact addresses, never `*`.
- Publish logs carry `channel` and the message `id`. Measure publish time. Never use `session_id` or full channel names as metric labels.
- Environment variables override the Centrifugo config file. After changing it, run `make restart` and `make health`, then try `make listen` with `make send`. `checkconfig` does not catch mis-indented YAML keys.
