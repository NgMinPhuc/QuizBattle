---
description: "Read before writing or reviewing: REST, proto and handlers"
trigger: model_decision
paths:
  - "**/openapi/**"
  - "**/*.proto"
  - "**/delivery/**"
---
# API and contracts

- Change the contract first, generate code, then write the handler.
- Handlers only convert types, validate input and call `usecase`. No business rules in handlers.
- Validate all input: type, length, range. Limit body size.
- Check permission per object, not only per role.
- Times are ISO 8601 in UTC. Lists are always paginated with a maximum limit.
- Return a dedicated type per API, never a raw `domain` or database struct: that easily leaks private fields.
- Only add fields; never change what an existing one means. Never reuse a removed proto field number.
- Clients ignore unknown fields.
