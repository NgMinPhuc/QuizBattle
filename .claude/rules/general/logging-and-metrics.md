---
description: "Read before writing or reviewing: Logs, metrics and health checks"
trigger: model_decision
paths:
  - "**/*.go"
---
# Logs and metrics

- Use `log/slog` with JSON. Keep the message constant and put data in separate fields.
- Every request has a `request_id`, passed through `context` and across service calls.
- `ERROR`: needs a human. `WARN`: failed but handled. `INFO`: milestones. `DEBUG`: details.
- Never log passwords, tokens or private user content.
- Don't log high-volume events at `INFO`.
- Metrics cover request count, error count and handling time.
- Metric labels take a small set of values. Never use user or record IDs as labels.
