---
description: "Read before writing or reviewing: Goroutines, locks, timeouts and shutdown"
trigger: model_decision
paths:
  - "**/*.go"
---
# Concurrency

- Shared state has one owner. Others send commands through a channel and never modify it directly.
- Every goroutine has a stop path through `context` and is waited for at shutdown.
- A long-running goroutine never uses a request `context`, or it would stop when the request ends.
- Never call the network or database while holding a mutex; never call the network inside a transaction.
- Channels, workers and retries are all bounded.
- Every outgoing call has a timeout. Retry only when safe to repeat.
- Duplicate requests are normal and must not corrupt data.
- Shutdown order: stop accepting work, wait for in-flight work with a deadline, then close connections.
- Optimize only with measurements, and record the numbers before and after.
