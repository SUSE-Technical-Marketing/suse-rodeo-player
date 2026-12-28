// The lab side: tabs, credentials and labs without a track.
import { enterLab, expect, goToStep, test } from "./support/fixtures";

test("tabs load once and keep running when hidden, also across chapters", async ({ page, lab }) => {
  await enterLab(page, lab);
  const terminal = page.frameLocator("iframe[title=Terminal]").locator("#out");
  await terminal.evaluate((n) => (n.textContent = "a running session"));
  await page.getByRole("tab", { name: "Product" }).click();
  await expect(page.frameLocator("iframe[title=Product]").getByText("Product page")).toBeVisible();
  await expect(page.locator("iframe[title=Terminal]")).toBeHidden();
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await page.locator("#cover .btn.primary").click();
  await page.getByRole("tab", { name: "Terminal" }).click();
  await expect(terminal).toHaveText("a running session");
  await page.getByRole("button", { name: "Reload this tab" }).click();
  await expect(terminal).toHaveText("");
});

test("the page itself never scrolls", async ({ page, lab }) => {
  await enterLab(page, lab);
  await expect(page.frameLocator("iframe[title=Terminal]").locator("#out")).toBeAttached();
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

test("the credentials open from the header and close with Escape", async ({ page, lab }) => {
  await enterLab(page, lab);
  await page.locator("#credsBtn").click();
  await expect(page.getByRole("dialog", { name: "Lab credentials" })).toContainText("pw-123");
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog", { name: "Lab credentials" })).toBeHidden();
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
