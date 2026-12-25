---
name: debug-root-cause
description: Find the root cause before fixing a bug. Use for bugs, failing tests, lost or duplicated realtime messages, or odd behavior ("lỗi", "không chạy", "sao lại thế"). Not for typos where the message already points to the line.
---
# Finding and fixing bugs

No fix until the root cause is known.

## 1. Find the cause

- Read the whole error message and stack trace.
- Reproduce the bug and write down the steps. If it is intermittent, run it repeatedly and collect more logs; don't guess.
- See which files changed recently (latest plan, `ls -lt`). The project has no commit history.
- Trace back from where it goes wrong to where the bad value is created, and fix it there.

For realtime bugs, check hop by hop and find the first one that is wrong:

1. Did `game-api` call publish, and with which `id`?
2. Did the gateway receive it, and what `error` did Centrifugo return?
3. Does `make listen CH=<channel>` show the message?
4. Did the client receive it, did it wrongly drop it as a duplicate `id`, and what is `recovered`?

Never print tokens, PINs or keys when adding logs.

## 2. Test a hypothesis

- Write one sentence: "The cause is X, because Y".
- Test it with the smallest change, one thing at a time. If wrong, revert before forming another hypothesis.
- Compare with something similar in the project that works.

## 3. Fix

- Write a test that reproduces the bug, run it and see it fail.
- Fix exactly the cause, with nothing else mixed in.
- Run that test and all related tests.

After three failed fixes, stop. Tell the user what was tried and what is known, and reconsider the design.

## Report

Root cause, fix, test added. If the cause wasn't found, say so.

Condensed from `systematic-debugging` in obra/superpowers (MIT, Copyright 2025 Jesse Vincent).
