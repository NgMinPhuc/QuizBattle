---
description: "Read before writing or reviewing: Backend layers and module boundaries"
trigger: model_decision
paths:
  - "**/*.go"
---
# Backend architecture

- Dependencies point inward only: `delivery` → `usecase` → `domain`; `infra` implements the interfaces the inner layers define.
- `domain` never imports a database, HTTP, gRPC, cache or any SDK.
- Modules talk through public interfaces and never read each other's tables.
- Define interfaces where they are used and keep them small (1–5 methods).
- HTTP, proto and database types never leak into `domain`; convert at the boundary.
- Wire dependencies in `cmd/`.
