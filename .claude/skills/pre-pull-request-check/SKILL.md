---
name: pre-pull-request-check
description: Check whether a branch is ready for a pull request, covering commits, conflicts, leaked keys, build and tests. Use before opening a PR.
---
# Check before opening a PR

```bash
bash .claude/skills/pre-pull-request-check/check.sh --base origin/dev
bash .claude/skills/pre-pull-request-check/check.sh --base origin/dev --skip-tests
```

Always pass `--base`: without it the script compares with `main`. For a `dev` → `main` PR, run it on `dev` with `--base origin/main`. There, "up to date" fails because of earlier merge commits; ignore that one only if `git log --no-merges origin/dev..origin/main` prints nothing.

`--skip-tests` is only for a quick look; the final run must include tests. Use `--no-fetch` when offline. `--max-lines N` changes the 400-line limit.

- **FAIL:** fix it and rerun. While anything is FAIL, don't say it is ready.
- **WARN:** fix it, or explain it in the PR description.
- **SKIP:** that part doesn't exist yet or was skipped. Tell the user.

The script can't judge everything, so also check:

- Read the whole diff again and use the `review-code` agent. For login, tokens and permissions, add `review-security`.
- Whether migrations can be rolled back.
- Whether unrelated changes slipped in.

If a key leaked, remove it from the code and tell the user to rotate it, because git history keeps it.
