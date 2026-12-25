---
name: git-commit
description: Write and create git commits following the project convention. Use when the user asks to commit, or to write or fix a commit message.
---
# Commit

1. Check `git status` and `git diff`. On `main` or `dev`, create a `<type>/<name>` branch from the latest `dev` first.
2. `git add` only the files of this change. Never `git add -A`. Never add `.env`.
3. `.claude/plans/`, `.claude/memories/`, `.claude/backups/` and `docs/nhat-ky/` are ignored on purpose. Never force-add them.
4. One change per commit, and tests must pass.

Messages are in English:

```
<type>(<scope>): <subject>

<why, if not obvious>
```

- `type`: feat, fix, refactor, test, docs, build, chore.
- `scope`: identity, quiz, game, gateway, realtime, web, api, deploy.
- `subject`: imperative, at most 72 characters, no trailing period.
- The body says why; it doesn't retell the diff.
- AI attribution lines follow the running tool's own instructions, if any.

Push only when the user asks.
