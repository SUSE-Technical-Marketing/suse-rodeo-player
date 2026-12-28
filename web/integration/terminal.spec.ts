import { enterLab, expect, HOME, openStep, openTab, PLAYER, read, Terminal, test } from "./lab";

test("typing works, as the student, and the session survives another tab", async ({ page }) => {
  await enterLab(page);
  const terminal = new Terminal(page);
  await terminal.ready();
  await terminal.run("id -un > who; KEEP=yes");
  await expect.poll(() => read(`${HOME}/who`)).toBe("student\n");
  await openTab(page, "Product");
  await openTab(page, "Terminal");
  await terminal.run("echo $KEEP > keep");
  await expect.poll(() => read(`${HOME}/keep`)).toBe("yes\n");
});

test("copy, then paste from another tab, and Enter runs it", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"], { origin: PLAYER });
  await enterLab(page);
  const terminal = new Terminal(page);
  await terminal.ready();
  const step = await openStep(page, "Say hello");
  await step.locator(".copy").click();
  expect((await page.evaluate(() => navigator.clipboard.readText())).trim()).toBe('echo "hello"\necho "world"');
  await openTab(page, "Product");
  await step.locator(".paste").click();
  await expect(page.getByRole("tab", { name: "Terminal" })).toHaveAttribute("aria-selected", "true");
  await expect.poll(() => terminal.text()).toContain('echo "world"');
  await page.keyboard.press("Enter"); // reaches the shell only if the terminal has the focus
  await expect.poll(() => terminal.output("hello", "world")).toEqual(["hello", "world"]);
});

test("pasting several lines runs nothing before Enter", async ({ page }) => {
  // Known: bash on SLES, Leap and Tumbleweed ships with bracketed paste off, so all
  // lines but the last run at once. Remove this when the installer turns it on, and
  // the setting from run.sh.
  test.fail();
  await enterLab(page);
  const terminal = new Terminal(page);
  await terminal.ready();
  await (await openStep(page, "Say hello")).locator(".paste").click();
  await expect.poll(() => terminal.text()).toContain('echo "world"');
  await page.waitForTimeout(500);
  expect(await terminal.output("hello", "world")).toEqual([]);
});

test("a paste while the terminal reloads is not lost", async ({ page }) => {
  await enterLab(page);
  const terminal = new Terminal(page);
  await terminal.ready();
  const paste = (await openStep(page, "Say hello")).locator(".paste");
  await page.getByRole("button", { name: "Reload this tab" }).click();
  await paste.click();
  await expect(paste).toHaveText(/Pasted/);
  await expect.poll(() => terminal.text()).toContain('echo "world"');
});

test("a paste while the terminal first loads is not lost", async ({ page }) => {
  await page.route("**/terminal/", async (route) => {
    await new Promise((done) => setTimeout(done, 1500));
    await route.continue();
  });
  await enterLab(page);
  const paste = (await openStep(page, "Say hello")).locator(".paste");
  await paste.click();
  await expect(paste).toHaveText(/Pasted/);
  await expect.poll(() => new Terminal(page).text()).toContain('echo "world"');
});

test("the shell learns the new size when the guide folds", async ({ page }) => {
  await enterLab(page);
  const terminal = new Terminal(page);
  await terminal.ready();
  const before = await terminal.columns();
  await page.locator("#foldBtn").click();
  await expect.poll(() => terminal.columns()).toBeGreaterThan(before);
  await terminal.run("tput cols > cols");
  await expect.poll(() => read(`${HOME}/cols`).trim()).toBe(String(await terminal.columns()));
});
