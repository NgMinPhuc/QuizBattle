---
description: "Read before writing or reviewing: Naming and writing Go and TypeScript"
trigger: model_decision
paths:
  - "**/*.go"
  - "**/*.ts"
  - "**/*.tsx"
---
# Code quality

- Follow the style already in the project. Find the closest example and match it.
- One concept, one name, matching the docs.
- Names carry meaning. Avoid `Manager`, `Helper`, `Util`, `Data`. Put units in names: `timeoutMs`.
- One job per function; return early instead of nesting `if`.
- Pass in the clock, randomness and ID generation so tests can control them.
- Don't build for needs that don't exist yet. Extract a shared function on the third repetition.
- Business numbers are named constants or config, not scattered in code.
- TypeScript uses `strict` and no `any`. Model states as unions instead of free strings.
- Comments say why. Delete dead code; don't leave code commented out.
- Never add `//nolint`, `@ts-ignore` or `eslint-disable` just to pass a check.
