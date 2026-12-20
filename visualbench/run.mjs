import { existsSync } from "node:fs";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
let playwright;
try {
  playwright = await import("playwright");
} catch {
  playwright = require("/Users/nicole/code/momnz/node_modules/playwright");
}
const { chromium } = playwright;

const FALLBACK_EXEC = [
  process.env.PLAYWRIGHT_CHROME,
  "/Users/nicole/Library/Caches/ms-playwright/chromium_headless_shell-1243/chrome-headless-shell-mac-arm64/chrome-headless-shell",
].filter(Boolean);
const executablePath = FALLBACK_EXEC.find((p) => existsSync(p));

const BASE = process.env.BASE_URL || "https://webfiddle.net";
const OUT = process.env.OUT_DIR || "visualbench/shots";
const VIEWPORTS = [
  { name: "phone-se", width: 320, height: 568, mobile: true },
  { name: "phone", width: 390, height: 844, mobile: true },
  { name: "tablet", width: 820, height: 1180, mobile: true },
  { name: "desktop", width: 1366, height: 800, mobile: false },
];

await mkdir(OUT, { recursive: true });
const browser = await chromium.launch(executablePath ? { executablePath } : {});
const problems = [];
const consoleErrors = [];

try {
  for (const vp of VIEWPORTS) {
    const ctx = await browser.newContext({
      viewport: { width: vp.width, height: vp.height },
      isMobile: vp.mobile,
      hasTouch: vp.mobile,
      deviceScaleFactor: 2,
    });

    // Homepage / Editor
    {
      const page = await ctx.newPage();
      page.on("pageerror", (err) => consoleErrors.push(`${vp.name} / pageerror: ${err.message}`));
      page.on("console", (msg) => {
        if (msg.type() === "error") consoleErrors.push(`${vp.name} / console.error: ${msg.text()}`);
      });
      await page.goto(BASE + "/", { waitUntil: "domcontentloaded", timeout: 30000 });
      await page.waitForTimeout(2500);
      const metrics = await page.evaluate((isMobile) => {
        const de = document.documentElement;
        const header = document.querySelector(".main-header");
        const headerH = header ? Math.round(header.getBoundingClientRect().height) : 0;
        const small = [];
        if (isMobile) {
          for (const el of document.querySelectorAll("header a, header button, .wf-onboard button, .wf-mobile-tabs button")) {
            const b = el.getBoundingClientRect();
            if (!b.width || !b.height || getComputedStyle(el).visibility === "hidden") continue;
            if (b.height < 40 || b.width < 40) {
              small.push(`${el.tagName.toLowerCase()}:${(el.textContent || el.getAttribute("aria-label") || "").trim().slice(0, 20)} ${Math.round(b.width)}x${Math.round(b.height)}`);
            }
          }
        }
        const broken = [...document.images]
          .filter((i) => i.complete && !i.naturalWidth)
          .map((i) => i.src);
        const cmCount = document.querySelectorAll(".CodeMirror").length;
        const hasFrame = !!document.querySelector("#web-iframe");
        const nav = performance.getEntriesByType("navigation")[0];
        return {
          overflow: de.scrollWidth - de.clientWidth,
          headerH,
          small,
          broken,
          cmCount,
          hasFrame,
          dcl: nav ? Math.round(nav.domContentLoadedEventEnd) : 0,
          load: nav ? Math.round(nav.loadEventEnd) : 0,
          title: document.title,
        };
      }, vp.mobile);
      const tag = `${vp.name} /`;
      if (metrics.overflow > 0) problems.push(`${tag}: horizontal overflow ${metrics.overflow}px`);
      if (metrics.broken.length) problems.push(`${tag}: broken images ${metrics.broken.join(",")}`);
      if (metrics.small.length) problems.push(`${tag}: small tap targets ${metrics.small.join("; ")}`);
      if (metrics.cmCount < 2) problems.push(`${tag}: expected 2 CodeMirror editors, got ${metrics.cmCount}`);
      console.log(`${tag} header=${metrics.headerH}px overflow=${metrics.overflow}px cm=${metrics.cmCount} iframe=${metrics.hasFrame} dcl=${metrics.dcl}ms load=${metrics.load}ms`);
      await page.screenshot({ path: join(OUT, `${vp.name}_home.png`) });

      // On phone, also exercise and screenshot the mobile tab switcher if present
      if (vp.name === "phone" && (await page.locator("#wf-mobile-tabs").count())) {
        for (const tab of ["css", "preview", "options"]) {
          const btn = page.locator(`#wf-mobile-tabs button[data-tab="${tab}"]`);
          if (await btn.count()) {
            await btn.click();
            await page.waitForTimeout(450);
            await page.screenshot({ path: join(OUT, `phone_tab_${tab}.png`) });
          }
        }
      }
      await page.close();
    }

    // Blog index
    {
      const page = await ctx.newPage();
      await page.goto(BASE + "/blog", { waitUntil: "domcontentloaded", timeout: 30000 });
      await page.waitForTimeout(300);
      const r = await page.evaluate(() => ({
        overflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
        broken: [...document.images].filter((i) => i.complete && !i.naturalWidth).map((i) => i.src),
      }));
      if (r.overflow > 0) problems.push(`${vp.name} /blog: horizontal overflow ${r.overflow}px`);
      if (r.broken.length) problems.push(`${vp.name} /blog: broken images ${r.broken.join(",")}`);
      if (vp.name === "phone" || vp.name === "desktop") {
        await page.screenshot({ path: join(OUT, `${vp.name}_blog.png`), fullPage: true });
      }
      await page.close();
    }

    // Login page (only phone and desktop screenshots)
    if (vp.name === "phone" || vp.name === "desktop") {
      const page = await ctx.newPage();
      page.on("pageerror", (err) => consoleErrors.push(`${vp.name} /login pageerror: ${err.message}`));
      await page.goto(BASE + "/login", { waitUntil: "domcontentloaded", timeout: 30000 });
      await page.waitForTimeout(500);
      const r = await page.evaluate(() => ({
        overflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
      }));
      if (r.overflow > 0) problems.push(`${vp.name} /login: horizontal overflow ${r.overflow}px`);
      await page.screenshot({ path: join(OUT, `${vp.name}_login.png`), fullPage: true });
      await page.close();
    }

    // Share modal screenshot on desktop and phone
    if (vp.name === "phone" || vp.name === "desktop") {
      const page = await ctx.newPage();
      await page.goto(BASE + "/", { waitUntil: "domcontentloaded", timeout: 30000 });
      await page.waitForTimeout(1500);
      const shareBtn = page.locator("#share");
      if (await shareBtn.count()) {
        await page.route("**/createfiddle*", (route) => route.fulfill({ status: 200, contentType: "text/plain", body: "success" }));
        await shareBtn.click();
        await page.waitForSelector(".wf-share", { timeout: 5000 }).catch(() => {});
        await page.waitForTimeout(400);
        await page.screenshot({ path: join(OUT, `${vp.name}_share.png`) });
      }
      await page.close();
    }

    await ctx.close();
  }
} finally {
  await browser.close();
}

console.log("\n=== CONSOLE / PAGE ERRORS ===");
if (consoleErrors.length) {
  for (const e of consoleErrors) console.log("ERR:", e);
} else {
  console.log("None");
}

console.log("\n=== PROBLEMS ===");
if (problems.length) {
  for (const p of problems) console.log("PROBLEM:", p);
} else {
  console.log("None");
}
