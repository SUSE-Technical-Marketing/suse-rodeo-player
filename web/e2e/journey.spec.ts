// A student's way through a track: lobby, cover, steps, check, complete, finish.
import { enterLab, expect, goToStep, openStep, step, test, where } from "./support/fixtures";

test("the first visit goes from the lobby to the cover to the working view", async ({ page, lab }) => {
  await page.goto(lab.url);
  await expect(page.getByRole("heading", { name: "Your lab is ready" })).toBeVisible();
  await expect(page.locator("#lobby")).toContainText("4 chapters");
  await page.getByRole("button", { name: "Enter lab" }).click();
  const cover = page.locator("#cover");
  await expect(cover.getByRole("heading", { name: "Arrive" })).toBeVisible();
  await expect(cover).toContainText("Get to know the lab.");
  await expect(cover).toContainText("2 tasks + 1 optional");
  await expect(cover).toContainText("Basic");
  await expect(cover.locator("strong")).toHaveText("chapter one");
  await cover.getByRole("button", { name: "Start mission" }).click();
  await expect(cover).toBeHidden();
  await expect(page.getByText("Chapter 1 is ready")).toBeVisible();
  expect((await lab.state()).entered).toBe(true);
});

test("a returning student lands in the working view", async ({ page, lab }) => {
  await enterLab(page, lab);
  await page.reload();
  await expect(page.getByRole("button", { name: "Check my work" }).first()).toBeVisible();
  await expect(page.locator("#lobby")).toBeHidden();
  await expect(page.locator("#cover")).toBeHidden();
});

test("a lab that starts over does not find the browser halfway through", async ({ page, lab }) => {
  await enterLab(page, lab);
  await page.evaluate(() => localStorage.setItem("rodeo-theme", "dark"));
  // While the page is open, and while it is not.
  await lab.startOver();
  await expect(page.getByRole("button", { name: "Enter lab" })).toBeVisible({ timeout: 15_000 });
  await page.getByRole("button", { name: "Enter lab" }).click();
  await page.getByRole("button", { name: "Start mission" }).click();
  await expect(page.getByText("Chapter 1 is ready")).toBeVisible();
  await page.goto("about:blank");
  await lab.startOver();
  await page.goto(lab.url);
  await expect(page.getByRole("button", { name: "Enter lab" })).toBeVisible();
  expect(await page.evaluate(() => localStorage.getItem("rodeo-theme"))).toBe("dark");
});

test("a failed check says what is missing, in the step it was run from", async ({ page, lab }) => {
  await enterLab(page, lab);
  await goToStep(page, "Leave a mark");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  const card = step(page, "Leave a mark").locator(".card.bad");
  await expect(card).toContainText("Not passed yet");
  await expect(card).toContainText("FAIL: no mark found in the lab");
  await expect(card).toContainText("Attempt 1");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await expect(card).toContainText("Attempt 2");
  await page.reload();
  await expect(card).toContainText("Attempt 2");
});

test("a passed check shows the chapter complete screen, then the next cover", async ({ page, lab }) => {
  await enterLab(page, lab);
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  const done = page.locator("#complete");
  await expect(done).toContainText("Chapter 1 complete");
  await expect(done).toContainText("Say hello");
  await expect(done).toContainText("2 · Explore");
  await expect(done).toContainText("Because students come first.");
  await done.getByRole("button", { name: "Continue" }).click();
  await expect(page.locator("#cover").getByRole("heading", { name: "Explore" })).toBeVisible();
});

test("the whole track can be finished", async ({ page, lab }) => {
  await enterLab(page, lab);
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  for (const label of ["Next chapter", "Next chapter", "Finish the track"]) {
    await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
    await page.locator("#cover .btn.primary").click();
    await page.locator("#actions").getByRole("button", { name: label }).click();
    await expect(page.locator("#complete")).toBeVisible();
  }
  await expect(page.locator("#complete")).toContainText("Track complete");
  await page.getByRole("button", { name: "Back to the lab" }).click();
  await expect(page.locator("#actions").getByRole("button", { name: "Track complete" })).toBeDisabled();
});

test("skipping asks first, solves the chapters and marks them as skipped", async ({ page, lab }) => {
  await enterLab(page, lab);
  await page.locator("#chapterMenuBtn").click();
  await page.locator("#chapterMenu button").nth(3).click();
  await expect(page.locator("#confirm")).toContainText("Skip to chapter 4?");
  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(page.locator("#confirm")).toBeHidden();
  expect((await lab.state()).current).toBe(0);
  await page.locator("#chapterMenuBtn").click();
  await page.locator("#chapterMenu button").nth(3).click();
  await page.getByRole("button", { name: "Skip ahead" }).click();
  await page.locator("#cover .btn.primary").click();
  await expect(where(page)).toHaveText("Chapter 4 of 4");
  expect((await lab.state()).skipped).toEqual([0, 1, 2]);
  await page.locator("#actions").getByRole("button", { name: "Finish the track" }).click();
  await expect(page.locator("#complete li.skipped")).toHaveCount(3);
});

test("a failed chapter setup can be retried", async ({ page, lab }) => {
  lab.touch("break-setup");
  await page.goto(lab.url);
  await page.getByRole("button", { name: "Enter lab" }).click();
  await page.getByRole("button", { name: "Start mission" }).click();
  await expect(page.locator("#result")).toContainText("The setup script exited with 1.");
  lab.remove("break-setup");
  await page.locator("#actions").getByRole("button", { name: "Retry chapter setup" }).click();
  await expect(page.locator("#actions").getByRole("button", { name: "Check my work" })).toBeEnabled();
});

test("a running step locks the actions and says what it does", async ({ page, lab }) => {
  lab.touch("slow");
  await page.goto(lab.url);
  await page.getByRole("button", { name: "Enter lab" }).click();
  await page.getByRole("button", { name: "Start mission" }).click();
  await expect(page.locator("#status")).toContainText("Setting up the chapter");
  await expect(page.locator("#primary")).toBeDisabled();
  await expect(page.locator("#primary")).toHaveText("Check my work");
});

test("a finished chapter can be read again, without its action button", async ({ page, lab }) => {
  await enterLab(page, lab);
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await page.locator("#cover .btn.primary").click();
  await page.locator("#segments button").first().click();
  await expect(page.locator("#reading")).toContainText("You are reading chapter 1. Your lab is on chapter 2.");
  await expect(page.locator("#primary")).toBeHidden();
  await expect(page.locator(".step.done")).toHaveCount(3);
  await page.getByRole("button", { name: "Back to chapter 2" }).click();
  await expect(openStep(page)).toHaveText("Look around");
});
