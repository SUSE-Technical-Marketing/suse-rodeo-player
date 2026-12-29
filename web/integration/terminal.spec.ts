import { enterLab, expect, HARVESTER, HOME, openStep, openTab, PLAYER, read, REMOTE, Terminal, test } from "./lab";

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
  await page.routeWebSocket(/\/terminal\?/, async (ws) => {
    await new Promise((done) => setTimeout(done, 1500));
    ws.connectToServer();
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
  const columns = async (name: string) => {
    await terminal.run(`tput cols > ${name}`);
    await expect.poll(() => read(`${HOME}/${name}`)).toMatch(/\d/);
    return Number(read(`${HOME}/${name}`));
  };
  const before = await columns("before");
  await page.locator("#foldBtn").click();
  await expect(page.locator("#guide")).toBeHidden();
  await expect.poll(() => columns("after")).toBeGreaterThan(before);
});

test("the pages of the products cannot open a terminal", async ({ page }) => {
  await enterLab(page);
  const opens = () =>
    new Promise<boolean>((done) => {
      const ws = new WebSocket("wss://127-0-0-1.sslip.io/terminal?cols=80&rows=24");
      ws.onopen = () => done(true);
      ws.onerror = () => done(false);
    });
  expect(await page.evaluate(opens)).toBe(true);
  await page.goto(`${HARVESTER}/`); // signed in here too
  expect(await page.evaluate(opens)).toBe(false);
});

test("each machine has its own terminal, and a paste goes to the one used last", async ({ page }) => {
  await enterLab(page);
  const paste = (await openStep(page, "Say hello")).locator(".paste");
  await openTab(page, "Vega");
  const vega = new Terminal(page, "Vega");
  await vega.ready();
  await vega.run('echo "$(id -un) ${SSH_CONNECTION% *}" > /srv/remote/who');
  await expect.poll(() => read(`${REMOTE}/who`)).toMatch(/^root 192\.168\.122\.1 \d+ 192\.168\.122\.9\n$/);

  await openTab(page, "Product");
  await paste.click();
  await expect(page.getByRole("tab", { name: "Vega" })).toHaveAttribute("aria-selected", "true");
  await expect.poll(() => vega.text()).toContain('echo "world"');
  await page.waitForTimeout(500);
  expect(await vega.output("hello", "world")).toEqual([]); // it waits for Enter here too
  await page.keyboard.press("Enter");
  await expect.poll(() => vega.output("hello", "world")).toEqual(["hello", "world"]);

  await openTab(page, "Terminal");
  expect(await new Terminal(page).output("hello", "world")).toEqual([]);
  await paste.click();
  await expect.poll(() => new Terminal(page).text()).toContain('echo "world"');
});
