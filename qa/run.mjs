// Power Ranking QA harness.
//
// Boots the Go server (or uses BASE_URL if set), then checks the home page
// and 404 at 3 phone sizes + desktop:
//   - zero console errors / page errors
//   - no horizontal overflow
//   - every network request is same-origin (no CDN/fonts/trackers)
//   - initial-viewport weight (HTML+CSS+above-the-fold images) < 500 KB
//   - below-the-fold flag images use loading="lazy"
// Din's review comments become permanent generic checks (2026-12-30):
//   - tabs are one bar on one row, no wrap, at every viewport
//   - no "hottest" wording; power-now subtitle
//   - no intro paragraph before #1: hero starts in the first viewport,
//     explanation sits at the bottom
//   - flag treatment F presentation: no border/plate/box-shadow frame,
//     shape-following drop-shadow, transparent background
//   - no Middle/Under Pressure buckets on home
//   - screenshots are per zone (zone-*.png), not one long full page,
//     including zone-masthead-tabs.png (header + tabs + masthead)
//   - Knocking on the Door is two deliberate rows, 2 over 3, on phone
//   - main title is a one-line statement, no question mark
//   - Top-10 flags inset from page/card edges, never edge-to-edge;
//     chip flags fully inside their pill; flags never crop (contain);
//     shape-following outline + lift shadow present (Din 2026-12-30)
//   - rank medallion beside the name on cards/trio, card flags
//     top-aligned in their slot (Din 2026-12-30, variant A)
// Screenshots land in QA_OUT (default qa/artifacts). Exits 1 on any failure.
//
// Usage: cd qa && npm install && npm run qa
// Env:   BASE_URL   use an already-running server instead of booting one
//        QA_OUT     screenshot/output directory
//        CHROMIUM_PATH  explicit Chromium executable (playwright-core)

import { chromium } from "playwright-core";
import { spawn, execFileSync } from "node:child_process";
import { mkdtempSync } from "node:fs";
import os from "node:os";
import { mkdir, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(here, "..");
const outDir = process.env.QA_OUT || path.join(here, "artifacts");
const port = 18080;
const baseURL = process.env.BASE_URL || `http://127.0.0.1:${port}`;

const VIEWPORTS = [
  { name: "phone-360", width: 360, height: 740 },
  { name: "phone-390", width: 390, height: 844 },
  { name: "phone-412", width: 412, height: 915 },
  { name: "desktop-1280", width: 1280, height: 800 },
];
const WEIGHT_BUDGET = 500_000;

async function waitForServer(url, tries = 60) {
  for (let i = 0; i < tries; i++) {
    try {
      const res = await fetch(`${url}/healthz`);
      if (res.ok) return;
    } catch { /* not up yet */ }
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error(`server did not come up at ${url}`);
}

async function checkPage(browser, viewport, urlPath, label) {
  const context = await browser.newContext({
    viewport: { width: viewport.width, height: viewport.height },
  });
  const page = await context.newPage();
  const consoleErrors = [];
  const requests = [];
  let transferred = 0;
  page.on("console", (msg) => {
    if (msg.type() === "error") consoleErrors.push(msg.text());
  });
  page.on("pageerror", (err) => consoleErrors.push(String(err)));
  page.on("request", (req) => requests.push(req.url()));
  page.on("response", async (res) => {
    try {
      const body = await res.body();
      transferred += body.length;
    } catch { /* redirects etc. */ }
  });

  const response = await page.goto(`${baseURL}${urlPath}`, {
    waitUntil: "networkidle",
  });
  const status = response.status();

  const metrics = await page.evaluate(() => {
    const imgs = [...document.querySelectorAll("img")];
    const tabs = [...document.querySelectorAll(".tab")];
    const hero = document.querySelector(".hero-card");
    const flag = document.querySelector(".flag-hero");
    const flagStyle = flag ? getComputedStyle(flag) : null;
    const about = document.querySelector(".about");
    const rock = document.querySelector(".rock");
    const knockingChips = [...document.querySelectorAll(".chips-knocking .chip")];
    const knockingRows = [];
    for (const chip of knockingChips) {
      const top = Math.round(chip.getBoundingClientRect().top);
      const row = knockingRows.find((r) => Math.abs(r.top - top) <= 2);
      if (row) row.count++; else knockingRows.push({ top, count: 1 });
    }
    const insetX = (inner, outer) => Math.min(
      inner.left - outer.left, outer.right - inner.right);
    const heroFlagRect = flag ? flag.getBoundingClientRect() : null;
    const cardFlagInsets = [...document.querySelectorAll(".cards .card, .trio .card")]
      .map((card) => {
        const f = card.querySelector(".flag");
        return f ? insetX(f.getBoundingClientRect(), card.getBoundingClientRect()) : null;
      }).filter((v) => v !== null);
    const chipFlagInsets = [...document.querySelectorAll(".chip")]
      .map((chip) => {
        const f = chip.querySelector(".flag-chip");
        if (!f) return null;
        const a = f.getBoundingClientRect(), b = chip.getBoundingClientRect();
        return Math.min(a.left - b.left, b.right - a.right,
                        a.top - b.top, b.bottom - a.bottom);
      }).filter((v) => v !== null);
    const h1 = document.querySelector(".masthead h1");
    const h1Style = h1 ? getComputedStyle(h1) : null;
    return {
      h1Text: h1 ? h1.textContent.trim() : "",
      // Text-node height only: the h1::after engraved rule is decoration.
      h1Lines: (() => {
        if (!h1 || !h1Style || !h1.firstChild) return null;
        const range = document.createRange();
        range.selectNodeContents(h1);
        return range.getBoundingClientRect().height /
          parseFloat(h1Style.lineHeight);
      })(),
      knockingRows: knockingRows.map((r) => r.count),
      tabTops: tabs.map((t) => Math.round(t.getBoundingClientRect().top)),
      tabCount: tabs.length,
      heroTop: hero ? Math.round(hero.getBoundingClientRect().top + window.scrollY) : null,
      viewportHeight: window.innerHeight,
      flagBorder: flagStyle?.borderTopWidth,
      flagBackground: flagStyle?.backgroundColor,
      flagBoxShadow: flagStyle?.boxShadow,
      flagFilter: flagStyle?.filter,
      flagObjectFits: [...new Set(imgs.map((i) => getComputedStyle(i).objectFit))],
      cardFlagPositions: [...new Set(
        [...document.querySelectorAll(".cards .flag, .trio .flag")]
          .map((i) => getComputedStyle(i).objectPosition))],
      medallions: [...document.querySelectorAll(".rank-medallion")].map((m) => ({
        text: m.textContent.trim(),
        // Medallion sits in the name row, below its flag, never on it.
        belowFlag: (() => {
          const card = m.closest(".card");
          const f = card ? card.querySelector(".flag") : null;
          return !!(f && m.getBoundingClientRect().top >=
            f.getBoundingClientRect().bottom - 1);
        })(),
      })),
      heroFlagInset: heroFlagRect
        ? Math.min(heroFlagRect.left, window.innerWidth - heroFlagRect.right)
        : null,
      cardFlagMinInset: cardFlagInsets.length ? Math.min(...cardFlagInsets) : null,
      chipFlagMinInset: chipFlagInsets.length ? Math.min(...chipFlagInsets) : null,
      aboutAfterRock: !!(about && rock &&
        (rock.compareDocumentPosition(about) & Node.DOCUMENT_POSITION_FOLLOWING)),
      scrollWidth: document.documentElement.scrollWidth,
      innerWidth: window.innerWidth,
      lazyImages: imgs.filter((i) => i.loading === "lazy").length,
      totalImages: imgs.length,
      brokenImages: imgs.filter((i) => i.complete && i.naturalWidth === 0).length,
      text: document.body.innerText,
    };
  });

  const shot = path.join(outDir, `${label}-${viewport.name}.png`);
  await page.screenshot({ path: shot, fullPage: false });
  if (label === "home" && viewport.name === "phone-390") {
    // Per-zone screenshots (Din 2026-12-30): separate shots per zone,
    // not one long full-page image. Scroll first so lazy flags load.
    await page.evaluate(async () => {
      for (let y = 0; y < document.body.scrollHeight; y += 600) {
        window.scrollTo(0, y);
        await new Promise((r) => setTimeout(r, 120));
      }
      window.scrollTo(0, 0);
    });
    await page.waitForTimeout(800);
    // Masthead + tabs zone (Din 2026-12-30): header through masthead.
    const mastheadBottom = await page.evaluate(() => {
      const m = document.querySelector(".masthead");
      return m ? Math.ceil(m.getBoundingClientRect().bottom + window.scrollY) : 300;
    });
    await page.screenshot({
      path: path.join(outDir, "zone-masthead-tabs.png"),
      clip: { x: 0, y: 0, width: viewport.width, height: mastheadBottom },
    });
    const zones = await page.$$("[data-zone]");
    for (const zone of zones) {
      const name = await zone.evaluate((el) =>
        el.dataset.zone.toLowerCase().replace(/[^a-z0-9]+/g, "-"));
      await zone.scrollIntoViewIfNeeded();
      await page.waitForTimeout(250);
      await zone.screenshot({ path: path.join(outDir, `zone-${name}.png`) });
    }
    await page.evaluate(() => window.scrollTo(0, 0));
  }
  await context.close();

  // The browser logs the 404 document itself as a console error; that is
  // the expected result for the 404 check, not a page defect.
  const realErrors = label === "404"
    ? consoleErrors.filter((e) => !e.includes("status of 404"))
    : consoleErrors;
  const external = requests.filter((u) => !u.startsWith(baseURL));
  return {
    label, viewport: viewport.name, status, consoleErrors: realErrors, external,
    transferred, screenshot: shot, ...metrics,
  };
}

async function main() {
  await mkdir(outDir, { recursive: true });
  let server = null;
  if (!process.env.BASE_URL) {
    // Build a real binary first: killing `go run` orphans the server child.
    const bin = path.join(mkdtempSync(path.join(os.tmpdir(), "pr-qa-")), "power-ranking");
    execFileSync("go", ["build", "-o", bin, "."], { cwd: repoRoot, stdio: "inherit" });
    server = spawn(bin, [], {
      cwd: repoRoot,
      env: { ...process.env, PORT: String(port) },
      stdio: "ignore",
    });
  }
  const failures = [];
  const results = [];
  try {
    await waitForServer(baseURL);
    const browser = await chromium.launch({
      executablePath: process.env.CHROMIUM_PATH || undefined,
    });
    for (const viewport of VIEWPORTS) {
      results.push(await checkPage(browser, viewport, "/", "home"));
    }
    results.push(await checkPage(browser, VIEWPORTS[1], "/no-such-page", "404"));
    await browser.close();
  } finally {
    if (server) server.kill();
  }

  for (const r of results) {
    const tag = `${r.label} @ ${r.viewport}`;
    if (r.label === "home" && r.status !== 200) failures.push(`${tag}: status ${r.status}`);
    if (r.label === "404" && r.status !== 404) failures.push(`${tag}: status ${r.status}, want 404`);
    if (r.consoleErrors.length) failures.push(`${tag}: console errors ${JSON.stringify(r.consoleErrors)}`);
    if (r.external.length) failures.push(`${tag}: external requests ${JSON.stringify(r.external)}`);
    if (r.scrollWidth > r.innerWidth) failures.push(`${tag}: horizontal overflow ${r.scrollWidth} > ${r.innerWidth}`);
    if (r.brokenImages) failures.push(`${tag}: ${r.brokenImages} broken images`);
    if (r.label === "home") {
      if (r.transferred >= WEIGHT_BUDGET) failures.push(`${tag}: transferred ${r.transferred} B >= ${WEIGHT_BUDGET} B budget`);
      // Hero flag is eager (fetchpriority); everything below it is lazy.
      if (r.totalImages === 0 || r.lazyImages < r.totalImages - 1) {
        failures.push(`${tag}: lazy images ${r.lazyImages}/${r.totalImages}`);
      }
      for (const want of ["TOP 10", "KNOCKING ON THE DOOR", "THE CHASING PACK",
        "ON THE EDGE", "ROCK BOTTOM", "five failing states of the week",
        "The countries holding power right now."]) {
        if (!r.text.includes(want)) failures.push(`${tag}: missing section "${want}"`);
      }
      for (const banned of ["THE MIDDLE", "UNDER PRESSURE", "hottest"]) {
        if (r.text.toLowerCase().includes(banned.toLowerCase())) {
          failures.push(`${tag}: banned content "${banned}" present`);
        }
      }
      // Tabs: one bar, one row, no wrap (Din 2026-12-30).
      if (r.tabCount !== 3 || new Set(r.tabTops).size !== 1) {
        failures.push(`${tag}: tabs not on one row: tops=${JSON.stringify(r.tabTops)}`);
      }
      // No intro before #1: hero begins within the first viewport.
      if (r.heroTop === null || r.heroTop > r.viewportHeight * 0.6) {
        failures.push(`${tag}: hero starts too low (${r.heroTop}px) — intro creep?`);
      }
      // Knocking on the Door: rows of 2 then 3 at phone widths.
      if (r.viewport.startsWith("phone") &&
          JSON.stringify(r.knockingRows) !== "[2,3]") {
        failures.push(`${tag}: Knocking rows ${JSON.stringify(r.knockingRows)}, want [2,3]`);
      }
      // Main title: one line, statement not question (Din 2026-12-30).
      if (r.h1Text.includes("?")) failures.push(`${tag}: title is a question: ${r.h1Text}`);
      if (r.viewport.startsWith("phone") && (r.h1Lines === null || r.h1Lines > 1.3)) {
        failures.push(`${tag}: title wraps (${r.h1Lines} lines)`);
      }
      if (!r.aboutAfterRock) failures.push(`${tag}: explanation not below Rock Bottom`);
      // Flag treatment F presentation: no frame border/plate/shadow box,
      // shape-following drop-shadow on the transparent derivatives.
      if (r.flagBorder !== "0px") failures.push(`${tag}: flag has frame border ${r.flagBorder}`);
      if (r.flagBackground !== "rgba(0, 0, 0, 0)") failures.push(`${tag}: flag background plate ${r.flagBackground}`);
      if (r.flagBoxShadow !== "none") failures.push(`${tag}: flag box-shadow frame ${r.flagBoxShadow}`);
      if (!String(r.flagFilter).includes("drop-shadow")) failures.push(`${tag}: flag missing drop-shadow (${r.flagFilter})`);
      // Outline (4 directional drop-shadows) + lift shadow (Din 2026-12-30):
      // the flag must read as a plate on the paper, not glued flat.
      const shadowLayers = (String(r.flagFilter).match(/drop-shadow/g) || []).length;
      if (shadowLayers < 5) failures.push(`${tag}: flag shadow layers ${shadowLayers}, want >= 5 (outline + lift)`);
      // Flags never crop (Din 2026-12-30): contain everywhere, never cover.
      if (JSON.stringify(r.flagObjectFits) !== '["contain"]') {
        failures.push(`${tag}: flag object-fit ${JSON.stringify(r.flagObjectFits)}, want ["contain"]`);
      }
      // Top-10 flags breathe (Din 2026-12-30): hero inset from the page
      // edges, card/trio flags inset from their card edges.
      if (r.heroFlagInset === null || r.heroFlagInset < 24) {
        failures.push(`${tag}: hero flag inset ${r.heroFlagInset}px, want >= 24`);
      }
      if (r.cardFlagMinInset === null || r.cardFlagMinInset < 4) {
        failures.push(`${tag}: card flag min inset ${r.cardFlagMinInset}px, want >= 4`);
      }
      // Rank medallion beside the name, flags top-aligned (Din
      // 2026-12-30, variant A): 6 cards + 3 trio, each below its flag.
      if (r.medallions.length !== 9 ||
          r.medallions.some((m) => !m.belowFlag || !/^\d+$/.test(m.text))) {
        failures.push(`${tag}: rank medallions ${JSON.stringify(r.medallions)}`);
      }
      if (JSON.stringify(r.cardFlagPositions) !== '["50% 0%"]') {
        failures.push(`${tag}: card flag object-position ${JSON.stringify(r.cardFlagPositions)}, want top-aligned ["50% 0%"]`);
      }
      // Chip flags fully inside their pill (Din 2026-12-30).
      if (r.chipFlagMinInset === null || r.chipFlagMinInset < 3) {
        failures.push(`${tag}: chip flag min inset ${r.chipFlagMinInset}px, want >= 3`);
      }
      if (/\bscore\b/i.test(r.text)) failures.push(`${tag}: score exposed`);
    }
    console.log(
      `${tag}: status=${r.status} transferred=${r.transferred}B ` +
      `consoleErrors=${r.consoleErrors.length} external=${r.external.length} ` +
      `overflow=${r.scrollWidth > r.innerWidth} lazy=${r.lazyImages}/${r.totalImages} ` +
      `broken=${r.brokenImages} shot=${r.screenshot}`);
  }

  await writeFile(path.join(outDir, "results.json"),
    JSON.stringify({ baseURL, results, failures }, null, 2));
  if (failures.length) {
    console.error(`\nQA FAIL (${failures.length}):`);
    for (const f of failures) console.error(`  - ${f}`);
    process.exit(1);
  }
  console.log("\nQA PASS");
}

await main();
