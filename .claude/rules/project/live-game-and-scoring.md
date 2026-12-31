---
description: "Read before writing or reviewing: Quiz Battle game loop, answers, scoring and PINs"
trigger: model_decision
paths:
  - "backend/game/internal/game/**"
  - "backend/game/internal/quiz/**"
  - "backend/game/migrations/**"
---
# Quiz Battle game

- Each live game has one goroutine that owns its state.
- Never return or publish the correct answer while a question is open. There must be a test asserting this.
- Check that the quiz belongs to the user and that the user is in the game.
- One person answers a question once: unique on (session, question, user, attempt_no). Answering twice or leaving twice must not corrupt scores.
- Scores are integers. Timings, score values and player limits are config or named constants.
- A failed publish must not stop the game; log it and let clients recover through `GET /state`.
- Always test: exactly at the deadline, late within and beyond 300 ms, tied scores, answering twice, disconnecting mid-question.
- Generate PINs with `crypto/rand`; rate-limit PIN attempts, answers and chat.
- Game logs carry `session_id`. `INFO` is for a game opened or ended, not for each answer. Never log PINs, chat content or the correct answer of an open question.
