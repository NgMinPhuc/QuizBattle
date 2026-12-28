---
name: plan-feature
description: Settle what to build and how before writing code, then write the plan file. Use when starting a feature or a large change, or when the request is still vague ("làm tính năng", "lên plan", "nên làm thế nào"). Not for bugs (use debug-root-cause) or changes you can show whole in one message.
---
# Plan a feature

No code until the user has agreed to the approach. If the user says to skip planning ("làm luôn", "khỏi plan"), stop using this skill and do the work.

## 1. Understand

- Read the relevant files in `docs/product/`, `docs/technical/` and the existing code first. Never ask what they already answer.
- Check `.claude/plans/` for an unfinished plan on the same topic; continue it instead of writing a new one.
- Restate the goal in one or two sentences: who it is for, what they can do afterwards.
- Ask only what would change the result, one question at a time, with your recommended answer. State the smaller choices as assumptions.

## 2. Choose an approach

- Give two or three real options with what each costs, and recommend one. If only one makes sense, say why.
- List what is out of scope.
- Name what needs approval first: a new library, a change to `backend/api/`, a schema change.
- Wait for the user to choose.

## 3. Write the plan

Save it to `.claude/plans/<stt>-<TenTiengViet>-<TenTiengAnh>-<status>.md`, for example `001-ThemDangNhap-AddLogin-todo.md`. `<stt>` is 3 digits: the highest existing number + 1, ignoring old files named by date. Both names are PascalCase without accents. `<status>` is `todo`, `doing`, `blocked` or `done`; it lives only in the file name, so rename the file when it changes. Write the content entirely in English, detailed but under 70 lines (80 at most), taking dates from `date`. Include:

- Goal, settled decisions with reasons, files to create or change and what each is for.
- Order: `backend/api/` contract, then `domain`, `usecase`, `infra`, `delivery`, then `web`. Drop the parts not touched.
- Steps as `- [ ]`. Each step gives one result that can be checked, with exact names and values from the docs.
- For each step, the test or command that proves it. Cover the failure cases: duplicate sends, exactly at the deadline, lost connection, no permission.

Before showing it, reread it once: every requirement has a step, names match across steps, nothing says "handle edge cases" without saying which.

## 4. Next

- Game rules, scoring and other logic: the `test-driven-development` skill.
- Three or more files in separate folders: suggest the `split-work-between-agents` skill.
- Tick each step as soon as it is done, and finish with the `verify-before-done` skill.

Condensed from `brainstorming` and `writing-plans` in obra/superpowers (MIT, Copyright 2025 Jesse Vincent).
