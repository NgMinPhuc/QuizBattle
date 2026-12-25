---
name: git-commit
description: Write and create git commits following the project convention. Use when the user asks to commit, or to write or fix a commit message.
---
> Not in use: the project is local, no commits. Delete this line to start using it.

# Commit

1. Check `git status` and `git diff`. On `main`, create a `feat/<name>` or `fix/<name>` branch first.
2. `git add` only the files of this change. Never `git add -A`. Never add `.env`.
3. Ask the user before committing `.claude/plans/`, `.claude/memories/` or `docs/nhat-ky/`.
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
