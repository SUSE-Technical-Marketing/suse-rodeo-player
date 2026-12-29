import { enterLab, expect, HARVESTER, HOME, labLink, openStep, openTab, PLAYER, read, REMOTE, Terminal, test } from "./lab";

test("every part of the lab reports healthy", async ({ page }) => {
  await page.goto(labLink());
  await expect
    .poll(async () => {
      const { items } = (await (await page.request.get(`${PLAYER}/api/health`)).json()) as { items: { name: string; ok: boolean | null }[] };
      return Object.fromEntries(items.map((i) => [i.name, i.ok]));
    })
    .toMatchObject({ Terminal: true, Product: true, Editor: true, Vega: true, Remote: true, Rancher: true, Missing: null }); // null: the lab has no such page
});

test("a product opens signed in inside its tab, with its API and websocket", async ({ page }) => {
  await enterLab(page);
  await openTab(page, "Product");
  const product = page.frameLocator("iframe[title=Product]");
  await expect(product.getByRole("heading", { name: "Harvester" })).toBeVisible();
  await expect(product.locator("#host")).toHaveText("hv.127-0-0-1.sslip.io");
  await expect(product.locator("#api")).toHaveText("200");
  await expect(product.locator("#ws")).toHaveText("echo ping");
});

test("a product that only lets another site frame it opens in its tab too, and in no other site", async ({ page, context }) => {
  await enterLab(page);
  await openTab(page, "Rancher");
  // The page in the stand-in's config.yml is /dashboard.
  await expect(page.frameLocator("iframe[title=Rancher]").getByRole("heading", { name: "Rancher" })).toBeVisible();

  const refused: string[] = [];
  const other = await context.newPage();
  other.on("requestfailed", (r) => refused.push(`${r.url()} ${r.failure()?.errorText}`));
  await other.goto(`${HARVESTER}/frames-rancher`);
  await expect.poll(() => refused).toContain("https://rancher.127-0-0-1.sslip.io/ net::ERR_BLOCKED_BY_RESPONSE");
});

test("work done in the terminals of both machines passes the check, and progress survives a restart", async ({ page, player }) => {
  await enterLab(page);
  const terminal = new Terminal(page);
  await terminal.ready();
  const check = page.getByRole("button", { name: "Check my work" }).first();
  await check.click();
  await expect(page.getByText("no mark found in the lab").first()).toBeVisible();
  await terminal.run("touch solved; echo done > touched");
  await expect.poll(() => read(`${HOME}/touched`)).toBe("done\n");
  await check.click();
  await expect(page.getByText("FAIL: vega is not ready").first()).toBeVisible();
  await expect(page.getByText("no mark found in the lab")).toHaveCount(0);

  await openTab(page, "Vega");
  const vega = new Terminal(page, "Vega");
  await vega.ready();
  await vega.run("touch /srv/remote/ready; echo done > /srv/remote/touched");
  await expect.poll(() => read(`${REMOTE}/touched`)).toBe("done\n");
  await check.click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await expect.poll(async () => (await (await page.request.get(`${PLAYER}/api/state`)).json()).current).toBe(1);

  await player.stop();
  await player.start();
  await page.reload();
  await expect(page.locator("#where")).toContainText("2");
});

test("a player that stops shows as a lost connection, and comes back", async ({ page, player }) => {
  await enterLab(page);
  await player.stop();
  const banner = page.getByText("Cannot reach your lab");
  await expect(banner).toBeVisible({ timeout: 15_000 });
  await expect(page.locator("#health")).toBeHidden();
  await player.start();
  await expect(banner).toBeHidden({ timeout: 15_000 });
});

test("the setups of both machines run together, each as root on its own", async ({ page }) => {
  await enterLab(page);
  // user | the machine's variable | the end of its address and port | what the other setup did | its own variable
  expect(read(`${REMOTE}/setup`)).toBe("root|polaris|.168.122.9 22|from the host|vega\n");
});

test("what the setups set shows at once, each machine with its own variables", async ({ page }) => {
  await enterLab(page);
  const step = await openStep(page, "Leave a mark");
  await expect(step).toContainText("Set by the lab host and vega: a secret & more, MINE not set.");
  expect(read(`${REMOTE}/track`)).toBe("once\n");
});
