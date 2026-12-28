---
description: "Read before changing agent rules, skills or hooks, or splitting work between agents"
trigger: model_decision
paths:
  - "AGENTS.md"
  - "CLAUDE.md"
  - ".claude/**"
  - ".agents/**"
---
# Agent setup

- Shared rules live only in `AGENTS.md` and `.claude/`. `.agents/*.json` points to them; never copy content there.
- After changing a hook, run `bash .claude/hooks/test-hooks.sh`.
- The main session writes the plan, then gives each worker a model and effort that suit its task. The main session also writes code itself.
- Product and technical decisions go in `docs/adr/`, project knowledge in `docs/`, working instructions in rules. Memories hold private notes and `adr-summary.md`, always in English with one line per ADR.
