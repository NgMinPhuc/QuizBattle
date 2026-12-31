---
name: split-work-between-agents
description: Plan the work, then split it across several workers run through Orca, each with its own agent, model and effort (for example gemini-4-neon-low, Claude Sonnet low). Use when the user wants to split work, create workers, hand work to another model or run several agents ("chia việc", "tạo worker", "giao việc"). Not for small tasks under about 3 files.
---
# Splitting work through Orca

The main session plans, splits the work, opens workers, then merges and verifies the results. It also codes the parts it keeps. Each worker runs a model that fits the difficulty of its task.

How to call Orca is in the `orchestration` skill; read it before running any `orca` command. This skill only covers how to split work in Quiz Battle.

## Should this be delegated

For tasks under about 3 files, do it yourself: writing the brief and checking the result takes longer. Give one large task to one agent. Run in parallel only when the parts don't touch each other's files.

## Steps

1. **Settle the contract first.** Edit `backend/api/openapi` and `backend/api/proto` and generate code before delegating.
2. **Split by folder with no overlap.** Natural areas: `backend/realtime`, `backend/game/internal/identity`, `quiz`, `game`, `web/src/realtime`, `web/src/features`.
3. **Show the user the split** and wait for approval. Each row states: task, folders it may edit, agent, model, effort. Include the parts the main session does itself.
4. **Share one folder** (`--worktree current`), no separate worktrees. At most 3 agents at once, because the machine has 8 GB of RAM.
5. **On results:** read the files they report changing, rerun the whole test suite yourself, then report to the user.

## Choosing a model

If the user names a model, use exactly that one; never swap it. Otherwise propose one in the table by difficulty:

- **Mechanical** (translating comments, renaming, text edits with an exact check): `antigravity` with `gemini-4-hydrogen-low`. Don't use neon here.
- **Light** (following an existing pattern, CRUD, sample data, simple UI): `antigravity` with `gemini-4-neon-low`, or `claude` with `sonnet`, effort `low`.
- **Medium** (APIs, screens with state, tests from a given case list): `gemini-4-neon-medium`, or `sonnet` with effort `medium`.
- **Hard** (scoring, live game lifecycle, concurrency, security): the main session does it, or `claude` with `opus`.

This is a starting point, not measured on this project. When a model fails at a kind of task, record it in memory to avoid it next time.

Commands to open a worker:

```
orca orchestration worker-start --environment local --worktree current --agent antigravity --model gemini-4-neon-low --spec-file <brief.md>
orca orchestration worker-start --environment local --worktree current --agent claude --model sonnet --effort low --spec-file <brief.md>
```

For Antigravity, effort is part of the model name; list models with `agy models`.

## When a result isn't good enough

Send it back to the same agent with the specific error and command output. If it is still wrong after two returns, the main session does it, or proposes a stronger model.

## Brief template

The other agent can't see this conversation, so the brief must stand on its own:

```
Goal: <one sentence>
Read: AGENTS.md, <the exact relevant docs>
May edit: <folders>
Must not edit: backend/api/, and anything outside the folders above
Requirements: <bullets, with exact values taken from the docs>
Already available: <functions and types from other parts, exact signatures>
Must create: <files, function names, parameters, return types other parts will call>
Tests that prove it is done: <test name, input, expected result>
Checks: <commands that must run and pass>
Report: files changed, check results, remaining work
```

A brief is good when the worker has no important decision left to make. Avoid vague lines such as "handle edge cases": state which case and which result. Don't write function bodies, except for algorithms the signature and tests don't fully define. The lighter the model, the more specific the brief.

Names and types must match across briefs; check them before opening workers.

## Notes

- Before delegating, have a point to go back to: commit the current work if the user asked for commits, otherwise copy uncommitted files in the folders to be edited to a temporary place outside the project.
- Workers only run tests in their own area; the coordinating agent runs anything that needs Docker.
- Only the coordinating agent may edit `go.mod` and `package.json`. Workers that need a library report it.
- Two agents never create migrations in the same round.

## Git

- All workers share one folder, so they share one branch. The main session creates it from `dev` before opening workers.
- Workers never commit, push or switch branches. The main session reviews `git diff` per area, reruns the whole test suite, then commits each area separately when the user has asked for commits.
