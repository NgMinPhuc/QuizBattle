---
name: verify-before-done
description: Verify that a piece of work is really finished before saying so. Use after finishing a feature, when receiving results from a worker, or when the user asks "xong chưa", "ổn chưa", "kiểm tra lại".
---
# Check before saying done

Conclude from commands you just ran, not from a feeling. For parts that have no code yet, write "not there yet"; don't count them as passed.

## 1. Run commands

Only for the parts that changed:

- **Backend:** in `backend/`, run `gofmt -l .` (must print nothing), `go vet ./...`, `go build ./...`, `go test -race ./...`.
- **Web:** the scripts present in `package.json`: lint, type check, test, build.
- **Migrations:** run `up`, `down`, `up` on a temporary database, never the one holding data.
- **Realtime, Docker:** `make health`, then `make listen` with `make send MSG=hello`.

## 2. Look over the change

- Matches the plan and `docs/product/`, with nothing extra.
- No answers leak while a question is open, and a test covers it.
- `gateway` and game code don't import each other.
- No leftover debug logs, commented-out code, skipped tests or keys in code.
- Docs match the new behavior. `.env.example` has every new variable.

## 3. Review when needed

- Game rules, game lifecycle: agent `review-code`.
- Login, tokens, permissions, uploads, chat: agent `review-security`.
- Game loop, publishing, list queries: agent `review-performance`.

If these agents aren't available (Antigravity), read the file of the same name in `.claude/agents/` and follow it yourself.

## Git

> Not in use: the project is local, no commits. Delete this line to start using it.

- `git status` and `git diff`: only files from this task, no `.env` or build output.
- Commit with the `git-commit` skill. Before opening a PR, run the `pre-pull-request-check` skill.

## Report

One line per item: passed, failed, or could not be checked and why. While anything fails, don't say done.
