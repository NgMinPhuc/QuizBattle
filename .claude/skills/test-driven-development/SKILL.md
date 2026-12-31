---
name: test-driven-development
description: Write the test first, see it fail, then write just enough code. Use when writing or changing game rules, scoring, state transitions, permissions or gateway logic, and when fixing a bug whose cause is known. Not for UI layout, config or generated code.
---
# Test first

If you never saw the test fail, you don't know that it tests anything.

## Before starting

List the cases from `docs/product/`, not from the code: normal, exactly at a limit, just past it, invalid input, sent twice, lost connection. If the docs don't give the expected result, ask; don't guess.

## The loop, one case at a time

1. **Red:** write one test for one behavior, named after the scenario and the result. Run only that test.
2. **Check the failure:** it must fail because the behavior is missing, not because of a typo or a build error. In Go, add an empty function first so that it compiles. If it passes right away, the behavior already exists or the test is wrong: find out which.
3. **Green:** write the least code that passes. No extra options for later.
4. **Run everything nearby:** `go test -race ./game/internal/<module>/...` or `./realtime/...`, or the test script in `web`.
5. **Clean up** names and duplication while the tests stay green. Then take the next case.

## Rules

- Pass in the clock and randomness; never `time.Sleep`.
- Use in-memory fakes for the repository and `Publisher`; never mock game rules.
- For a bug, the first test reproduces it.
- Never loosen or skip a test to make it pass. If the test is wrong, say why before changing it.
- Code written before its test: write the test, then break the code on purpose to see the test fail.

## Example

`docs/product/game-rules.md` says a 20-second question answered correctly after 5 seconds scores 875. Write the test expecting `875`, see it fail, then write the formula. Next cases: 0 seconds, exactly 20 seconds, a wrong answer.

## Report

Cases covered, command results, and any case the docs leave open.

Condensed from `test-driven-development` in obra/superpowers (MIT, Copyright 2025 Jesse Vincent).
