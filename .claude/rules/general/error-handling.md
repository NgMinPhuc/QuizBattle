---
description: "Read before writing or reviewing: Error handling, timeouts, retries and errors returned to clients"
trigger: model_decision
paths:
  - "**/*.go"
  - "**/*.ts"
  - "**/*.tsx"
---
# Error handling

- Never ignore an error. If it is deliberate, state why right there.
- Either handle it or return it. Don't log and return at every layer.
- Wrap errors with context (`fmt.Errorf("...: %w", err)`).
- Business errors are variables or types in `domain`, compared with `errors.Is` or `errors.As`, never by string.
- Map errors to HTTP or gRPC codes in exactly one place in `delivery`.
- Clients receive only a `code` and a readable message, never SQL, paths or stack traces.
- Retry only transient errors such as timeouts and lost connections, with a maximum count and exponential backoff plus jitter.
- No `panic` in business code. `recover` only in middleware and the outermost loop of a long-running goroutine, then log.
- Release bodies, rows and transactions on every path with `defer`.
