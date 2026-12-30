---
name: write-english-code
description: Write code and comments in short, plain English, and translate Vietnamese comments. Use when writing or editing any code, config, script, SQL, Dockerfile or Compose file, or when the user asks to translate comments ("comment tiếng Anh", "dịch comment").
---
# English code and comments

English costs fewer tokens than Vietnamese and every tool reads it well.

## In English

Names, comments, log messages, error codes, test names, and comments in config, SQL, Makefiles and Dockerfiles.

## Stays in Vietnamese

- Text a person reads on screen: UI strings, `make help` descriptions (`## ...`), `echo` and check-script output, diagram labels, dashboard titles.
- Files under `docs/`, except comments inside their scripts and styles.
- `docs/reference/` and the wireframe files: never touch them.

## Writing a comment

- Say why, or give a limit that the code can't show. Delete comments that only repeat the code.
- One line if possible, at most 100 characters per line. Plain words, no filler.
- Keep exact values, units, names, links and ADR numbers.

## Translating existing comments

1. Change only the comment text. Never change code, keys, values, strings, indentation or line order.
2. Keep every fact and warning. Shorten the wording, not the meaning.
3. If a comment is wrong or unclear, translate it as it is and report it.
4. Prove nothing else changed: `git diff` shows only comment lines, and the file's own check passes (`docker compose config -q`, `node --check`, `make -n help`).

Example:

- Before: `# Không chờ khoẻ: một Centrifugo hỏng thì web vẫn phải vào được qua bản còn lại`
- After: `# Don't wait for healthy: if one Centrifugo is down, the web must still work through the other`
