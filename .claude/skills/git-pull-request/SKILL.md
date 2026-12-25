---
name: git-pull-request
description: Name branches, open pull requests, write descriptions, review and merge. Use when the user asks to create a branch, open a PR or merge.
---
# Branches and pull requests

## Branches

- Name: `<type>/<short-description>`, for example `feat/join-by-pin`. Same `type` set as the `git-commit` skill.
- Flow: working branch → `dev` → `main`, each step through a PR.
- Branch from the latest `dev`, keep it short-lived, one task per branch.
- Never push directly to `dev` or `main`. To overwrite your own branch use `--force-with-lease`, never `--force`.

## Steps

1. `git switch -c <type>/<description>`, commit with the `git-commit` skill.
2. Run the `pre-pull-request-check` skill. Don't open a PR while anything is FAIL.
3. Once the user agrees, `git push -u origin <branch>` and `gh pr create --base dev --draft`.
4. `gh pr checks <number> --watch`. If something fails, fix it on the branch and push again.
5. When the local check has no FAIL, GitHub checks (if any) pass and there are no conflicts, run `gh pr ready <number>` and merge without asking again: `gh pr merge <number> --squash --delete-branch`. Otherwise stop and report.

## From `dev` to `main`

Open this PR only when the user asks:

1. Run the `pre-pull-request-check` skill on `dev`, then `gh pr create --base main --head dev`.
2. Under the same conditions as step 5 above, merge without asking again: `gh pr merge <number> --merge`. Never squash: `dev` and `main` would lose their shared history and later PRs would conflict.
3. Never delete `dev`.

## Title and description

The title follows the commit message format; it becomes the squash commit's subject. Description:

```
## Why
<the problem being solved>
## What changed
- <one line per behavior change>
## How to test
<commands or steps, expected result, the pre-pull-request-check summary line>
## Risk & rollback
<what it affects, how to go back>
```

Attach screenshots for UI changes.

## Review

- Prefix each comment: `blocker:`, `suggestion:`, `nit:` or `question:`. Only `blocker:` stops a merge.
- Every comment gets an answer: a fix, or the reason for not fixing.
- New work goes in another PR.
- If a merge breaks `dev` or `main`, revert first and find the cause later.
