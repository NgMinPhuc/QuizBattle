---
name: cross-agent-review
description: Have the other kind of agent (Antigravity reviews what Claude wrote, and vice versa) review changes through Orca. Use when the user wants a cross review or a second opinion on code ("review chéo").
---
# Cross review

Two different models catch different bugs. Most valuable for game rules, scoring, concurrent code and the gateway.

1. Run the tests first. If they fail, fix them before asking for a review.
2. Hand it to the other kind of agent with `--worktree current`, following the `orchestration` skill. State clearly that it is read-only.
3. The brief contains: the goal of the change, the list of changed files, the docs that define correct behavior. Don't reveal what you suspect.

```
Review this change. Read-only, do not edit files.
Goal: <one sentence>
Look at: <changed files> and their callers
Reference: AGENTS.md, <docs>
For each issue give file:line, a concrete scenario that goes wrong, and severity (blocker, should fix, minor).
If you can't give a scenario, drop it. If there are no issues, say so.
```

4. Verify each issue in the code yourself; don't take it on trust. Fix real ones together with a test.
5. Tell the user which issues were right, which were not and why. If both sides still disagree after two rounds, let the user decide.

## Git

> Not in use: the project is local, no commits. Delete this line to start using it.

- Replace the file list with a diff: `git diff main...HEAD`. The reviewer still reads the callers.
- Put fixes from the review in separate commits so they are easy to recheck.
