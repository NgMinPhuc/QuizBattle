# 003 — Limit each match to 10 players and 10 spectators

- **Date:** 2026-12-23
- **Status:** Accepted, temporary

## Context
An earlier version of the plan allowed 50 people. The system should run well at a small scale before growing.

## Decision
Each match accepts at most 10 players and 10 spectators. The limit is per match, not for the whole system.

## Consequences
- Keep both limits in configuration, never hard-coded.
- Raising them needs a new ADR once small matches are stable.
