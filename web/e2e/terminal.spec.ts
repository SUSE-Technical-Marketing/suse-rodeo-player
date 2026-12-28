// The terminal tab, with a real shell behind it.
import { enterLab, expect, goToStep, run, screen, step, test } from "./support/fixtures";

const newShell = "New shell";

test("a shell that ended makes way for a new one", async ({ page, lab }) => {
  await enterLab(page, lab);
  await run(page, "echo gone $((40 + 2)); exit");
  await expect(page.getByText("This shell has ended.")).toBeVisible();
  await expect(screen(page)).toContainText("gone 42"); // its last words stay
  await page.keyboard.press("Enter");
  await expect(page.getByText("This shell has ended.")).toBeHidden();
  await expect(screen(page)).not.toContainText("gone 42");
  await run(page, "exit");
  await page.getByRole("button", { name: newShell }).click();
  await run(page, "echo back $((40 + 2))");
  await expect(screen(page)).toContainText("back 42");
});

test("a paste after the shell ended goes to a new one", async ({ page, lab }) => {
  await enterLab(page, lab);
  await goToStep(page, "Say hello");
  await run(page, "exit");
  await expect(page.getByRole("button", { name: newShell })).toBeVisible();
  await step(page, "Say hello").getByText("Paste in terminal").click();
  await expect(screen(page)).toContainText('echo "world"');
  await expect(page.getByRole("button", { name: newShell })).toBeHidden();
});

test("without a terminal, a paste goes to the clipboard and the page says what happened", async ({ page, lab, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.routeWebSocket(/\/terminal\?/, (ws) => void ws.close({ code: 4000 }));
  await enterLab(page, lab);
  await expect(page.getByText("The connection to the terminal was lost")).toBeVisible();
  await goToStep(page, "Say hello");
  await step(page, "Say hello").locator(".paste").click();
  await expect(step(page, "Say hello").locator(".paste")).toHaveText("Copied, paste it");
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('echo "hello"\necho "world"');
});

test("selecting text copies it, and so does Ctrl+Shift+C", async ({ page, lab, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await enterLab(page, lab);
  await run(page, "clear; echo; echo pick-$((40 + 2))");
  const line = screen(page).locator("> div", { hasText: /^pick-42/ });
  const clipboard = () => page.evaluate(() => navigator.clipboard.readText());
  await line.dblclick({ position: { x: 10, y: 8 }, force: true });
  await expect.poll(clipboard).toContain("pick");
  await page.evaluate(() => navigator.clipboard.writeText("other"));
  await page.keyboard.press("Control+Shift+C");
  await expect.poll(clipboard).toContain("pick");
});
