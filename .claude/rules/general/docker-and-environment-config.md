---
description: "Read before writing or reviewing: Docker Compose, Makefile and environment variables"
trigger: model_decision
paths:
  - "deploy/**"
  - "Makefile"
  - ".env.example"
  - "**/cmd/**"
  - "**/Dockerfile"
---
# Configuration

- Read config from environment variables and check it is complete at startup. If something is missing, stop and name the variable without printing any value.
- When adding a variable, update `.env.example` with a one-line explanation.
- Keys never go in config files, compose or a Dockerfile; pass them as environment variables.
- Ports on dev machines bind to `127.0.0.1` only.
- Pin image versions, never `latest`. Every service has a healthcheck.
- Never delete a volume without asking.
