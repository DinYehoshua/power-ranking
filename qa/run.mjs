// Power Ranking QA harness.
//
// Boots the Go server (or uses BASE_URL if set), then checks the home page
// and 404 at 3 phone sizes + desktop:
//   - zero console errors / page errors
//   - no horizontal overflow
//   - every network request is same-origin (no CDN/fonts/trackers)
//   - initial-viewport weight (HTML+CSS+above-the-fold images) < 500 KB
//   - below-the-fold flag images use loading="lazy"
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
    return {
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
    // Scroll through so lazy flags load before the full-page shot.
    await page.evaluate(async () => {
      for (let y = 0; y < document.body.scrollHeight; y += 600) {
        window.scrollTo(0, y);
        await new Promise((r) => setTimeout(r, 120));
      }
      window.scrollTo(0, 0);
    });
    await page.waitForTimeout(800);
    await page.screenshot({ path: path.join(outDir, "home-phone-390-full.png"), fullPage: true });
    await page.evaluate(() => document.querySelector(".rock")?.scrollIntoView());
    await page.waitForTimeout(600);
    await page.screenshot({ path: path.join(outDir, "home-phone-390-rock-bottom.png") });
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
        "THE MIDDLE", "UNDER PRESSURE", "ON THE EDGE", "ROCK BOTTOM",
        "five failing states of the week"]) {
        if (!r.text.includes(want)) failures.push(`${tag}: missing section "${want}"`);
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
