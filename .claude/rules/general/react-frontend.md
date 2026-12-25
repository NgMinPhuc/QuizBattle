---
description: "Read before writing or reviewing: React UI and client code"
trigger: model_decision
paths:
  - "web/**"
  - "**/*.tsx"
---
# Frontend

- Build the phone screen first, following the wireframe.
- Every screen with data has all states: loading, empty, error, loaded.
- Separate data fetching from display. Keep server data in one place; derive values instead of storing a second copy.
- On leaving a screen, cancel subscriptions, timers and requests.
- Drop late responses that no longer match what is on screen.
- Disable submit buttons on click to prevent double submits; on error, re-enable them and tell the user what to do.
- Never convey meaning by color alone. Everything works with the keyboard.
- Use semantic elements (`button`, `label`), visible focus, and respect `prefers-reduced-motion`.
- Never inject HTML from users. `VITE_*` variables are visible in the browser; keep no keys there.
- Colors and spacing come from the Tailwind config; no one-off hex values.
