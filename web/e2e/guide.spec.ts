// The guide panel: steps, track content, copy and paste, folding, themes.
import type { Locator } from "@playwright/test";
import { rmSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { startBackend } from "./support/backend";
import { enterLab, expect, goToStep, openStep, run, screen, step, test } from "./support/fixtures";

test.beforeEach(async ({ page, lab }) => enterLab(page, lab));

test("ticking a step moves on and is remembered", async ({ page }) => {
  await goToStep(page, "Say hello");
  await step(page, "Say hello").getByRole("button", { name: "Mark as done" }).click();
  await expect(openStep(page)).toHaveText("Leave a mark");
  await page.reload();
  await expect(step(page, "Say hello")).toHaveClass(/done/);
  await goToStep(page, "Say hello");
  await step(page, "Say hello").getByRole("button", { name: "Done · undo" }).click();
  await expect(step(page, "Say hello")).not.toHaveClass(/done/);
});

test("track content cannot run code in the page", async ({ page }) => {
  await goToStep(page, "Leave a mark");
  const crafted = step(page, "Leave a mark").getByText("A crafted link");
  await expect(crafted).toBeVisible();
  await expect(step(page, "Leave a mark").locator("iframe, script")).toHaveCount(0);
  await expect(step(page, "Leave a mark").locator("img[onerror]")).toHaveCount(0);
  expect(await page.evaluate(() => (window as { pwned?: string }).pwned)).toBeUndefined();
});

test("track markup renders: variables, callouts, images and the track's own style", async ({ page }) => {
  const mark = step(page, "Leave a mark");
  await goToStep(page, "Leave a mark");
  await expect(mark.locator("p .rodeo-var")).toHaveText("p&ss<word>");
  await expect(mark.locator("pre .rodeo-var")).toHaveText("p&ss<word>");
  await expect(mark.locator(".rodeo-var-missing")).toHaveText("NOBODY_SET_THIS not set");
  await expect(mark.locator(".brandmark")).toHaveCSS("letter-spacing", "3px");
  await expect(mark.getByAltText("A dot")).toHaveJSProperty("naturalWidth", 1);
  await goToStep(page, "Say hello");
  await expect(step(page, "Say hello").locator(".callout.warning")).toContainText("Mind the gap.");
});

test("the track's own style stays in the track's text", async ({ page }) => {
  // It asks again: the terminal replaces its lines while it draws them.
  const font = (part: Locator, want: RegExp) => expect(part.first()).toHaveCSS("font-family", want);
  const mark = step(page, "Leave a mark");
  await goToStep(page, "Leave a mark");
  await font(mark.locator(".content p"), /^SUSE, sans-serif$/);
  await font(mark.locator("pre > code"), /^"SUSE Mono", monospace$/);
  expect(await page.evaluate(async () => (await document.fonts.load('14px "SUSE Mono"')).length)).toBe(1);

  await run(page, "echo plain");
  await font(screen(page).locator("span"), /ui-monospace/);
  await page.getByRole("tab", { name: "Editor" }).click();
  await page.locator(".tree").getByRole("button", { name: "notes.txt", exact: true }).click();
  await font(page.locator(".cm-line"), /ui-monospace/);
  await font(page.getByRole("tab", { name: "Editor" }), /system-ui/);
});

test("a track's stylesheets from elsewhere are not asked for", async ({ page }) => {
  const refused: string[] = [];
  page.on("console", (m) => { if (m.text().includes("Content Security Policy")) refused.push(m.text()); });
  await page.reload();
  await expect(openStep(page)).toBeVisible();
  await goToStep(page, "Leave a mark");
  await expect(step(page, "Leave a mark").locator(".brandmark")).toHaveCSS("letter-spacing", "3px"); // the style is there
  expect(refused).toEqual([]);
});

test("a real track keeps its own look in every chapter", async ({ page }) => {
  const track = join(dirname(fileURLToPath(import.meta.url)), "../../internal/track/testdata/suse-virt-rodeo");
  const real = await startBackend({ track });
  try {
    await page.goto(real.url);
    const { chapters } = (await (await page.request.get(`${real.url}/api/state`)).json()) as { chapters: unknown[] };
    expect(chapters).toHaveLength(8);
    for (const chapter of chapters.keys()) {
      const move = await page.request.post(`${real.url}/api/${chapter ? "skip" : "enter"}`, {
        headers: { "X-Rodeo-Player": "1" },
        data: chapter ? { chapter: chapter - 1, target: chapter } : { chapter },
      });
      expect(move.ok()).toBe(true);
      await expect.poll(async () => (await (await page.request.get(`${real.url}/api/state`)).json()).busy).toBeNull();
      await page.reload();
      await expect(page.locator(".content .story").first()).toHaveCSS("border-left", "5px solid rgb(212, 175, 55)");
    }
  } finally {
    real.stop();
    rmSync(real.home, { recursive: true, force: true, maxRetries: 10, retryDelay: 50 });
  }
});

test("pale track colours are made readable in each theme", async ({ page }) => {
  await goToStep(page, "Leave a mark");
  const pale = page.locator(".brandmark");
  await expect(pale).not.toHaveCSS("color", "rgb(238, 238, 238)");
  await page.locator("#theme").click(); // light
  await page.locator("#theme").click(); // dark
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(pale).toHaveCSS("color", "rgb(238, 238, 238)");
});

test("the theme is remembered", async ({ page }) => {
  await page.locator("#theme").click();
  await page.locator("#theme").click();
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
});

test("code can be copied", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await goToStep(page, "Say hello");
  await step(page, "Say hello").getByRole("button", { name: "Copy to clipboard" }).click();
  await expect(step(page, "Say hello").locator(".copy")).toHaveText("Copied");
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('echo "hello"\necho "world"');
});

test("code can be pasted into the terminal without running it", async ({ page }) => {
  await page.getByRole("tab", { name: "Product" }).click();
  await goToStep(page, "Say hello");
  await step(page, "Say hello").getByText("Paste in terminal").click();
  await expect(page.getByRole("tab", { name: "Terminal" })).toHaveAttribute("aria-selected", "true");
  await expect(screen(page)).toContainText('echo "world"');
  await page.waitForTimeout(300);
  const lines = async () => (await screen(page).locator("> div").allInnerTexts()).map((l) => l.trim());
  expect(await lines()).not.toContain("hello");
  await page.keyboard.press("Enter"); // it goes to the terminal, not to the button that was clicked
  await expect.poll(lines).toEqual(expect.arrayContaining(["hello", "world"]));
});

test("the guide folds into a card and opens again", async ({ page }) => {
  await goToStep(page, "Say hello");
  await page.locator("#foldBtn").click();
  await expect(page.locator("#guide")).toBeHidden();
  const card = page.locator("#float");
  await expect(card).toContainText("Say hello");
  await card.getByRole("button", { name: "Check my work" }).click();
  await expect(card).toContainText("Not passed yet.");
  await page.reload();
  await expect(card).toBeVisible();
  await card.getByRole("button", { name: "Open guide" }).click();
  await expect(step(page, "Say hello").locator(".card.bad")).toBeVisible();
});

test("the guide can be resized with the keyboard and keeps its width", async ({ page }) => {
  const width = () => page.locator("#guide").evaluate((n) => Math.round(n.getBoundingClientRect().width));
  const before = await width();
  await page.locator("#splitter").press("ArrowRight");
  await expect.poll(width).toBe(before + 24);
  await page.reload();
  await expect.poll(width).toBe(before + 24);
  await page.locator("#splitter").dblclick();
  await expect.poll(width).toBe(before);
});

test("the story can be read again", async ({ page }) => {
  await page.locator("#storyBtn").click();
  await expect(page.locator("#cover")).toContainText("The story of chapter one.");
  await page.getByRole("button", { name: "Continue mission" }).click();
  await expect(page.locator("#cover")).toBeHidden();
});
