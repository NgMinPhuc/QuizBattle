---
description: "Read before writing or reviewing: Quiz Battle screens"
trigger: model_decision
paths:
  - "web/**"
---
# Quiz Battle web

- The wireframe is `docs/product/wireframe.html`.
- In-game screens also have a reconnecting state.
- Count down from `ends_at` and the `server_now` offset, never from the device clock.
- Receive messages only through `web/src/realtime`; never use `centrifuge-js` directly in screens.
- Distinguish answers by the letters A–D, not color alone.
- Drop late responses for an old question; never overwrite the one on screen.
