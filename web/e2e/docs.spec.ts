// The way through docs/example-track. It keeps the example working, and with
// SCREENSHOTS=1 (`mise run screenshots`) it takes the pictures in docs/images.
import { expect, test, type Page } from "@playwright/test";
import { once } from "node:events";
import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { basename, dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { startBackend, type Backend } from "./support/backend";
import { goToStep, run, screen, serveTabs, step } from "./support/fixtures";

const docs = join(dirname(fileURLToPath(import.meta.url)), "../../docs");

test.use({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: 2 });

async function picture(page: Page, name: string): Promise<void> {
  if (!process.env["SCREENSHOTS"]) return;
  await page.mouse.move(0, 0); // nothing under the pointer lights up
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(400); // scrolling and fading
  await page.screenshot({ path: join(docs, "images", `${name}.png`), animations: "disabled" });
}

/** The website of the lab: what a web server would make of the student's files. */
async function serveWebsite(page: Page, lab: Backend): Promise<void> {
  await page.route("**/website/**", (r) => {
    const name = basename(new URL(r.request().url()).pathname);
    const file = name === "website" ? "index.html" : name;
    const path = join(lab.home, "website", file);
    if (!existsSync(path)) return r.fulfill({ status: 404, body: "Not found" }); // before the setup
    return r.fulfill({ contentType: file.endsWith(".css") ? "text/css" : "text/html", body: readFileSync(path, "utf8") });
  });
}

test("the example track, from the lobby to the end", async ({ page }) => {
  const up = createServer((_, answer) => answer.end("up")).listen(0, "127.0.0.1");
  await once(up, "listening");
  const probe = `http://127.0.0.1:${(up.address() as AddressInfo).port}/`;
  const lab = await startBackend({
    track: join(docs, "example-track"), title: "Spring Fair Rodeo", probes: { "8080": probe, terminal: probe, editor: probe },
  });
  try {
    // A prompt that says nothing about the computer this runs on.
    writeFileSync(join(lab.home, ".bash_profile"), "PS1='student@lab:\\w> '\nunset PROMPT_COMMAND\n");
    await serveTabs(page, lab);
    await serveWebsite(page, lab);
    const website = page.frameLocator('iframe[title="Website"]');
    const check = page.locator("#primary", { hasText: "Check my work" });
    const tab = (name: string) => page.getByRole("tab", { name });

    await page.goto(lab.url);
    await expect(page.getByRole("heading", { name: "Your lab is ready" })).toBeVisible();
    await picture(page, "lobby");
    await page.getByRole("button", { name: "Enter lab" }).click();
    await expect(page.locator("#cover").getByRole("heading", { name: "Your own page" })).toBeVisible();
    await picture(page, "chapter");
    await page.getByRole("button", { name: "Start mission" }).click();
    await expect(check).toBeEnabled();
    await page.getByRole("button", { name: "Open the website" }).click();
    await tab("Website").click();
    await page.getByRole("button", { name: "Reload this tab" }).click(); // it was open before the setup
    await expect(website.getByRole("heading")).toHaveText("A new website");
    await picture(page, "guide");

    await goToStep(page, "Write a heading");
    await check.click();
    await expect(step(page, "Write a heading")).toContainText("The heading still says: A new website");
    await picture(page, "check-failed");

    await tab("Editor").click();
    await page.locator(".tree").getByRole("button", { name: "index.html", exact: true }).click();
    await page.locator(".cm-content").getByText("A new website").dblclick();
    await page.keyboard.press("Home");
    for (let i = 0; i < "<h1>".length; i++) await page.keyboard.press("ArrowRight");
    for (let i = 0; i < "A new website".length; i++) await page.keyboard.press("Shift+ArrowRight");
    await page.keyboard.type("Welcome to the spring fair");
    await expect(page.locator(".save")).toHaveText("Saved");
    await expect.poll(() => readFileSync(join(lab.home, "website/index.html"), "utf8")).toContain("<h1>Welcome to the spring fair</h1>");
    await picture(page, "editor");
    await check.click();
    await expect(page.locator("#complete")).toContainText("Chapter 1 complete");
    await picture(page, "chapter-complete");

    await page.getByRole("button", { name: "Continue" }).click();
    await page.locator("#cover .btn.primary").click();
    await expect(check).toBeEnabled();
    await tab("Terminal").click();
    await expect(page.locator(".step.open .rodeo-var").first()).toHaveText("blue-otter");
    await run(page, "cd ~/website");
    await run(page, "echo blue-otter > release.txt");
    await run(page, "cat release.txt");
    await expect(screen(page)).toContainText(/^blue-otter|blue-otter\s*student/m);
    await picture(page, "terminal");
    await page.locator("#credsBtn").click();
    await expect(page.locator("#credsPop")).toContainText("Product");
    await picture(page, "credentials");
    await page.locator("#credsBtn").click();
    await check.click();
    await expect(page.locator("#complete")).toContainText("Chapter 2 complete");

    await page.getByRole("button", { name: "Continue" }).click();
    await page.locator("#cover .btn.primary").click();
    await page.locator("#foldBtn").click();
    await tab("Website").click();
    await page.getByRole("button", { name: "Reload this tab" }).click();
    await expect(website.getByRole("heading")).toHaveText("Welcome to the spring fair");
    await picture(page, "folded");
  } finally {
    lab.stop();
    up.close();
    rmSync(lab.home, { recursive: true, force: true, maxRetries: 10, retryDelay: 50 });
  }
});
