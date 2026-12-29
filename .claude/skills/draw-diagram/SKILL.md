---
name: draw-diagram
description: Draw or update a diagram in the docs as an HTML file and screenshot it to PNG with Playwright. Use when the user asks for a diagram, architecture model or flow, or to change an image in docs/images ("vẽ sơ đồ", "mô hình", "diagram", "cập nhật hình").
---

# Draw a diagram

Each diagram is a pair in `docs/images/` with the same name: `<name>.html` is the source, `<name>.png` is what the docs show. Keep and commit both. Never edit or generate the PNG any other way.

## Update an existing diagram

1. Edit only the lines that change in `docs/images/<name>.html`. Don't rewrite the file.
2. Run `make diagrams NAME=<name>`. It fails when text leaves the drawing or its box; fix the HTML and rerun.
3. Open that one PNG only if the layout changed: a box or arrow was added, moved or resized, or an arrow label got much longer. The script can't see arrows crossing text or boxes overlapping. For wording or color changes, step 2 is enough.
4. If the meaning changed, update the text around the image in the docs.

`table-relations.html` is generated: change the migration, `docs/technical/data.md` or `docs/tools/database_html.py`, run `make db-html`, then step 2.

## Draw a new one

1. Copy the closest existing HTML as the start: `architecture` for components, `game-lifecycle` for states, `live-game-flow` for messages over time, `realtime-message-flow` for short chains.
2. Keep one inline `<svg>` with fixed `width`, `height` and `viewBox`, and an `aria-label` in Vietnamese. No external fonts, images or scripts.
3. Wrap each box as `<g class="box <color>">` with one `<rect>` and its texts, so the overflow check covers it.
4. Cream background, brown text and lines. Light pink boxes for the part the diagram is about (usually realtime), cream-white for the rest, red only for failure. Copy the hex values from an existing diagram. Add `later` for parts not built yet.
5. Run `make diagrams NAME=<name>`, open the PNG to check it, then link it from the docs with Vietnamese alt text.

`make diagrams` without `NAME` redraws everything; use it only after changing `render.mjs` or shared styles.
