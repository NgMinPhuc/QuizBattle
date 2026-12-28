// Screenshots docs/images/<name>.html into <name>.png beside it. Run through `make diagrams`.
import { createRequire } from 'node:module';
import { existsSync, readdirSync, realpathSync } from 'node:fs';
import { delimiter, join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const DIR = resolve('docs/images');
// npx puts playwright on PATH, not on Node's import path.
const bin = process.env.PATH.split(delimiter).map((d) => join(d, 'playwright')).find((f) => existsSync(f));
if (!bin) throw new Error('playwright not found, run this through `make diagrams`');
const { chromium } = createRequire(realpathSync(bin))('playwright');

const only = process.argv.slice(2).filter(Boolean);
const all = readdirSync(DIR).filter((f) => f.endsWith('.html')).map((f) => f.slice(0, -5));
const unknown = only.filter((n) => !all.includes(n));
if (unknown.length) throw new Error(`no such diagram: ${unknown.join(', ')}`);

const browser = await chromium.launch();
let failed = false;
try {
  const page = await browser.newPage({ deviceScaleFactor: 2, colorScheme: 'light', viewport: { width: 1600, height: 1200 } });
  for (const name of only.length ? only : all) {
    await page.goto(pathToFileURL(join(DIR, `${name}.html`)).href);
    // Text that leaves the drawing or its own box is the usual mistake, so report it.
    const problems = await page.evaluate(() => {
      const svg = document.querySelector('svg').getBoundingClientRect();
      const boxes = [...document.querySelectorAll('g.box')];
      const out = (r, b) => r.left < b.left - 1 || r.right > b.right + 1 || r.top < b.top - 1 || r.bottom > b.bottom + 1;
      return [
        ...[...document.querySelectorAll('svg text')].filter((t) => out(t.getBoundingClientRect(), svg)).map((t) => `outside the drawing: ${t.textContent}`),
        ...boxes.flatMap((g) => [...g.querySelectorAll('text')].filter((t) => out(t.getBoundingClientRect(), g.querySelector('rect').getBoundingClientRect())).map((t) => `wider than its box: ${t.textContent}`)),
      ];
    });
    if (problems.length) { failed = true; console.error(`${name}: ${problems.join('; ')}`); }
    await page.locator('svg').first().screenshot({ path: join(DIR, `${name}.png`) });
    console.log(`docs/images/${name}.png`);
  }
} finally {
  await browser.close();
}
if (failed) process.exitCode = 1;
