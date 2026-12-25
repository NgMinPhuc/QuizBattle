---
description: "Read before writing or reviewing: Quiz Battle names, contracts and docs"
trigger: model_decision
paths:
  - "backend/**"
  - "web/**"
  - "docs/**/*.md"
---
# Quiz Battle conventions

- Use these names: `session`, `quiz`, `question`, `player`, `host`. Don't mix `game`, `match` and `room` for the same session; `game` is the module name, `room` appears only in channel names.
- Contracts live in `backend/api/openapi` and `backend/api/proto`. Paths and error codes follow `docs/technical/api.md`; if a new code is needed, add it there, never invent one in code.
- Product rules live in `docs/product/`; tests take expected values from there.
- Docs: file names in English, content in Vietnamese, only project content (no schedules, internship or grading). The only exception is `docs/nhat-ky/`, the daily reports.
