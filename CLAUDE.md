@AGENTS.md

## Claude only

- Plans live in `.claude/plans/`, decisions in `docs/adr/`, private notes in `.claude/memories/`. Write plans and memories in English; ADRs may be in any language. After changing an ADR, update its line in `.claude/memories/adr-summary.md`. Plan files are named `<stt>-<TenTiengViet>-<TenTiengAnh>-<status>.md`; ADRs and memories use the same name without the status, except `MEMORY.md` and `adr-summary.md`.
- To split work across workers, each on its own model, use the `split-work-between-agents` skill; to have the other agent review, use `cross-agent-review`.
