// The lab side: tabs, credentials and labs without a track.
import { enterLab, expect, goToStep, run, screen, test } from "./support/fixtures";

test("tabs load once and keep running when hidden, also across chapters", async ({ page, lab }) => {
  await enterLab(page, lab);
  await run(page, "echo a running $((40 + 2))");
  await expect(screen(page)).toContainText("a running 42");
  await page.getByRole("tab", { name: "Product" }).click();
  await expect(page.frameLocator("iframe[title=Product]").getByText("Product page")).toBeVisible();
  await expect(screen(page)).toBeHidden();
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await page.locator("#cover .btn.primary").click();
  await page.getByRole("tab", { name: "Terminal" }).click();
  await expect(screen(page)).toContainText("a running 42");
  await page.getByRole("button", { name: "Reload this tab" }).click();
  await expect(screen(page)).not.toContainText("a running 42");
});

test("the page itself never scrolls", async ({ page, lab }) => {
  await enterLab(page, lab);
  await expect(screen(page)).toContainText(/[$#>]/);
  const size = await page.evaluate(() => [document.documentElement.scrollHeight, document.documentElement.scrollWidth]);
  expect(size).toEqual([900, 1440]);
});

test("a button in the text opens its tab, and a tab without an address says so", async ({ page, lab }) => {
  await enterLab(page, lab);
  await goToStep(page, "Say hello");
  await page.getByRole("button", { name: "Open the product" }).click();
  await expect(page.getByRole("tab", { name: "Product" })).toHaveAttribute("aria-selected", "true");
  await page.getByRole("tab", { name: "Missing" }).click();
  await expect(page.getByText("This tab is not set up on this lab.")).toBeVisible();
});

test("a virtual browser shows its page, and a site that needs its own window gets one", async ({ page, lab, context }) => {
  await context.route("https://docs.example/**", (r) => r.fulfill({ contentType: "text/html", body: "<h1>The docs</h1>" }));
  await page.route("**/rancher/dashboard", (r) => r.fulfill({ contentType: "text/html", body: "<h1>Rancher page</h1>" }));
  await enterLab(page, lab);
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await page.locator("#cover .btn.primary").click();
  await page.getByRole("tab", { name: "Rancher" }).click();
  await expect(page.frameLocator("iframe[title=Rancher]").getByText("Rancher page")).toBeVisible();
  await expect(page.getByRole("link", { name: "Open in a new browser tab" })).toHaveAttribute("href", "/rancher/dashboard");
  await page.getByRole("tab", { name: "Elsewhere" }).click();
  await expect(page.getByText("This tab is not set up on this lab.")).toBeVisible();

  for (const opener of [page.getByRole("tab", { name: "Docs" }), page.getByRole("button", { name: "Read the docs" }), page.getByRole("link", { name: "Open Docs" })]) {
    const [popup] = await Promise.all([page.waitForEvent("popup"), opener.click()]);
    await expect(popup.getByText("The docs")).toBeVisible();
    await popup.close();
  }
  await expect(page.getByText("Docs opens in a browser tab of its own.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Reload this tab" })).toBeHidden();
});

test("the credentials open from the header and close with Escape", async ({ page, lab }) => {
  await enterLab(page, lab);
  await page.locator("#credsBtn").click();
  await expect(page.getByRole("dialog", { name: "Lab credentials" })).toContainText("pw-123");
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog", { name: "Lab credentials" })).toBeHidden();
});

test("a sign-in that a chapter's setup makes up is added to the credentials", async ({ page, lab }) => {
  const dialog = page.getByRole("dialog", { name: "Lab credentials" });
  await enterLab(page, lab);
  await page.locator("#credsBtn").click();
  await expect(dialog).toContainText("pw-123");
  await expect(dialog).not.toContainText("Shop");
  await page.keyboard.press("Escape");
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await page.locator("#cover .btn.primary").click();
  await page.locator("#credsBtn").click();
  await expect(dialog).toContainText("keeper");
  await expect(dialog).toContainText("pw-456");
});

test.describe("without a track", () => {
  test.use({ noTrack: true });

  test("the lab shows its tabs, the web guide and the credentials", async ({ page, lab }) => {
    await page.goto(lab.url);
    await page.getByRole("button", { name: "Enter lab" }).click();
    await expect(page.getByRole("tab", { name: "Product" })).toBeVisible();
    await expect(page.locator("#segments")).toBeHidden();
    await expect(page.locator("#float").getByText("Workshop guide and credentials")).toBeVisible();
    await page.locator("#guideBtn").click();
    await expect(page.getByRole("link", { name: "Open the workshop guide" })).toHaveAttribute("href", "https://example.com/guide");
    await expect(page.locator("#guide")).toContainText("pw-123");
    await page.reload();
    await expect(page.locator("#guide")).toBeVisible();
  });
});
