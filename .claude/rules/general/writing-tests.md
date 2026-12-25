---
description: "Read before writing or reviewing: How to write Go and web tests"
trigger: model_decision
paths:
  - "**/*.go"
  - "**/*.test.ts"
  - "**/*.test.tsx"
---
# Testing

- Expected values come from the product docs, never copied from what the code currently returns.
- Never wait with `time.Sleep`. Use a fake clock, or wait on a condition with a timeout.
- Business rules and bug fixes: write the test first, see it fail for the right reason, then write the code.
- UI, config and generated code don't require test-first.
- Go uses table-driven tests and always runs with `-race`.
- Mock at the boundaries (repository, publisher, clock); never mock business rules.
- Cover the edges: exactly at a limit, just past it, duplicate requests, lost connections.
- One behavior per test, with a name stating scenario and result. Assert the exact value or error code, not just "an error".
- Tests pass in any order and create and clean up their own data.
- Prefer in-memory fakes over deep mocks. Integration tests use a real database.
- A flaky test is a bug: find the cause; never rerun until it passes.
