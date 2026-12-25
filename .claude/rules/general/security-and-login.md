---
description: "Read before writing or reviewing: Login, permissions, tokens and uploads"
trigger: model_decision
paths:
  - "**/identity/**"
  - "**/auth/**"
  - "**/gateway/**"
  - "**/delivery/**"
---
# Security

- Deny by default. If a permission check errors, deny.
- `user_id` comes from the token, never from the body or query.
- Hash passwords with bcrypt. Bcrypt accepts at most 72 bytes, so limit the length at input.
- JWT: pin the algorithm when verifying and always check expiry. Never write your own crypto.
- Generate tokens and codes with `crypto/rand`. Compare secrets in constant time.
- Store refresh tokens hashed; send them in an `HttpOnly`, `SameSite` cookie.
- Rate-limit login and every endpoint that can be guessed or spammed.
- Failed logins return one identical message that never reveals whether the email exists.
- CORS lists exact addresses, never `*`.
- Image uploads: limit size, detect type by content, generate the file name. Reject SVG.
- Anything users type is untrusted: limit length, and render as plain text, not HTML.
