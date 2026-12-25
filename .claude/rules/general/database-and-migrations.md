---
description: "Read before writing or reviewing: SQL, migrations and data constraints"
trigger: model_decision
paths:
  - "**/migrations/**"
  - "**/seeds/**"
  - "**/*.sql"
  - "**/infra/**"
---
# Database

- Always use query parameters, never string concatenation.
- Change the schema through a new migration with both `up` and `down`. Never edit a migration that has run on another machine.
- Put important constraints in the database, not only in code.
- Times are `timestamptz` in UTC.
- List queries always have a limit. No queries inside loops.
- Keep transactions short, with no network calls inside.
- Sample data goes in `seeds/`, never in migrations.
- Select only the needed columns, no `SELECT *`. Sort columns must come from an allow-list.
- Index for real queries. Check `EXPLAIN` for new queries on hot paths.
- When two writers may change the same row, use `SELECT ... FOR UPDATE` or a conditional `UPDATE`; never read then overwrite.
- Test migrations through `up`, `down`, then `up` again.
