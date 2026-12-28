// Bugs of the page before this one. They must stay fixed.
import { enterLab, expect, goToStep, openStep, serveTabs, step, test, where } from "./support/fixtures";

test("a tab left on an older chapter cannot complete the next one", async ({ page, lab, context }) => {
  await enterLab(page, lab);
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await page.locator("#cover .btn.primary").click();
  await expect(page.locator("#primary")).toHaveText("Next chapter");

  const stale = await context.newPage();
  await serveTabs(stale);
  await stale.goto(lab.url);
  await expect(stale.locator("#primary")).toHaveText("Next chapter");
  // Hold back the background refresh, so this tab really is behind.
  let hold = true;
  await stale.route("**/api/state", (r) => (hold ? r.abort() : r.fallback()));
  await page.locator("#primary").click();
  await expect(page.locator("#complete")).toBeVisible();
  hold = false;
  await stale.locator("#primary").evaluate((b: HTMLButtonElement) => b.click());
  await expect.poll(async () => (await lab.state()).busy).toBeNull();
  await stale.waitForTimeout(500);
  expect((await lab.state()).completed).toEqual([0, 1]);
  await expect(where(stale)).toHaveText("Chapter 3 of 4");
});

test("an idle tab follows the lab", async ({ page, lab, context }) => {
  await enterLab(page, lab);
  const other = await context.newPage();
  await serveTabs(other);
  await other.goto(lab.url);
  await expect(where(other)).toHaveText("Chapter 1 of 4");
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await expect(page.locator("#complete")).toBeVisible();
  await expect(where(other)).toHaveText("Chapter 2 of 4", { timeout: 12_000 });
});

test("a failed check is still explained after opening the chapter again", async ({ page, lab }) => {
  await enterLab(page, lab);
  await goToStep(page, "Say hello");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await expect(step(page, "Say hello").locator(".card.bad")).toBeVisible();
  const loaded = page.waitForResponse("**/api/chapter/0");
  await page.locator("#segments button").first().click();
  await (await loaded).finished();
  await page.waitForTimeout(300); // let the page render the answer
  await expect(step(page, "Say hello").locator(".card.bad")).toContainText("FAIL: no mark found");
});

test("a new chapter opens on its first task, not on an optional step", async ({ page, lab }) => {
  await enterLab(page, lab);
  await expect(openStep(page)).toHaveText("Say hello", { timeout: 2_000 });
});

test("the page works when the browser blocks storage", async ({ page, lab }) => {
  await page.addInitScript(() => {
    Object.defineProperty(window, "localStorage", { get() { throw new Error("blocked"); } });
  });
  await enterLab(page, lab);
  await expect(page.locator("#cover")).toBeHidden({ timeout: 2_000 });
  await step(page, "Say hello").getByRole("button", { name: "Mark as done" }).click({ timeout: 2_000 });
  await expect(step(page, "Say hello")).toHaveClass(/done/, { timeout: 2_000 });
});

test("an expired session says how to get back in", async ({ page, lab }) => {
  await enterLab(page, lab);
  await page.route("**/api/**", (r) => r.fulfill({ status: 401, contentType: "text/html", body: "locked" }));
  await page.locator("#primary").click();
  await expect(page.getByText("Open your lab link again")).toBeVisible({ timeout: 2_000 });
});

test("a paste right after reloading the terminal goes to the new one", async ({ page, lab }) => {
  await enterLab(page, lab);
  await goToStep(page, "Say hello");
  const out = page.frameLocator("iframe[title=Terminal]").locator("#out");
  await expect(out).toBeAttached();
  await page.route("**/terminal/", async (r) => {
    await new Promise((done) => setTimeout(done, 500));
    await r.fallback();
  });
  await page.getByRole("button", { name: "Reload this tab" }).click();
  await step(page, "Say hello").getByText("Paste in terminal").click();
  await page.waitForResponse("**/terminal/");
  await expect(out).toHaveText('echo "hello"\necho "world"');
});

test("a stopped player behind Caddy is a lost connection, not a healthy lab", async ({ page, lab }) => {
  await enterLab(page, lab);
  let down = true;
  await page.route("**/api/**", (r) => (down ? r.fulfill({ status: 502 }) : r.fallback()));
  await expect(page.getByText("Cannot reach your lab")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator("#health")).toBeHidden();
  down = false;
  await expect(page.getByText("Cannot reach your lab")).toBeHidden({ timeout: 10_000 });
});

test("a lost connection is shown, and goes away by itself", async ({ page, lab }) => {
  lab.touch("slow");
  await page.goto(lab.url);
  await page.getByRole("button", { name: "Enter lab" }).click();
  await page.getByRole("button", { name: "Start mission" }).click();
  await expect(page.locator("#status")).toContainText("Setting up");
  let down = true;
  await page.route("**/api/state", (r) => (down ? r.abort() : r.fallback()));
  await expect(page.getByText("Cannot reach your lab")).toBeVisible({ timeout: 10_000 });
  down = false;
  await expect(page.getByText("Cannot reach your lab")).toBeHidden({ timeout: 10_000 });
  await expect(page.locator("#primary")).toHaveText("Check my work");
});

test("on a narrow window the guide lies over the lab instead of squeezing it", async ({ page, lab }) => {
  await page.setViewportSize({ width: 768, height: 900 });
  await enterLab(page, lab);
  const lab_ = await page.locator("#lab").boundingBox();
  expect(lab_!.width).toBeGreaterThan(600);
  await expect(page.locator("#guide")).toBeVisible();
});
