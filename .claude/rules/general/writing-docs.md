---
description: "Read before writing or reviewing: .md files in docs/ and the README"
trigger: model_decision
paths:
  - "docs/**/*.md"
  - "README.md"
---
# Writing docs

- Write for the reader: what they need to know and can do afterwards. Cut the rest.
- Short paragraphs with bullets. Almost no tables. No icons, no colors.
- Each fact lives in one place; link to it elsewhere. Don't add a file while an existing one can hold the content.
- Diagrams are HTML in `docs/images/`, screenshotted to a PNG of the same name. To add or change one, use the `draw-diagram` skill; never edit the PNG.
- Run commands before documenting them. State clearly what doesn't exist yet.
- When code changes behavior, update the docs in the same task. If docs and code disagree, ask which is right.
- `docs/product/` and `docs/technical/` are the main docs; `README.md` is the index. The HTML in `docs/reference/` is frozen; don't update it.
- Docs cover the project only: no assignment brief, mentor, grading, weekly schedule or working hours, and no self-praise.
- File and folder names are in English, content in Vietnamese; ADRs in `docs/adr/` have no language rule. Explain a concept in one line.
