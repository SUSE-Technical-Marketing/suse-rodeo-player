// The guide in another language. The sample track has Spanish texts of two of its four chapters.
import type { Page } from "@playwright/test";
import { enterLab, expect, goToStep, openStep, run, screen, step, test } from "./support/fixtures";

const button = (page: Page) => page.getByRole("button", { name: /^Language of the guide/ });
async function choose(page: Page, language: string): Promise<void> {
  await button(page).click();
  await page.getByRole("list", { name: "Language of the guide" }).getByRole("button", { name: language }).click();
}

test("the language changes in the middle of a chapter, and nothing else does", async ({ page, lab }) => {
  await enterLab(page, lab);
  await run(page, "echo still here $((40 + 2))");
  await expect(screen(page)).toContainText("still here 42");
  await goToStep(page, "Say hello");
  await step(page, "Say hello").getByRole("button", { name: /done/i }).first().click();
  await expect(openStep(page)).toHaveText("Leave a mark");

  await choose(page, "Español");
  await expect(openStep(page)).toHaveText("Deja una marca");
  await expect(page.locator(".step.open")).toContainText("La contraseña es p&ss<word>");
  await expect(step(page, "Saluda")).toHaveClass(/\bdone\b/);
  await expect(page.locator("#chapterTitle")).toHaveText("1 · Llegada");
  await expect(page.locator("#guideBody")).toHaveAttribute("lang", "es");
  await expect(page.getByRole("tab", { name: "Archivos" })).toBeVisible();
  await expect(screen(page)).toContainText("still here 42");
  await expect(button(page)).toBeFocused();

  await page.reload();
  await expect(openStep(page)).toHaveText("Deja una marca");
  await choose(page, "English");
  await expect(openStep(page)).toHaveText("Leave a mark");
});

test("the screens between chapters follow, and a chapter without a good translation is in English", async ({ page, lab }) => {
  await enterLab(page, lab);
  lab.touch("solved");
  await page.getByRole("button", { name: "Check my work" }).first().click();
  const complete = page.locator("#complete");
  await expect(complete.getByRole("heading", { name: "Arrive" })).toBeVisible();
  await choose(page, "Español");
  await expect(complete.getByRole("heading", { name: "Llegada" })).toBeVisible();
  await expect(complete).toContainText("Saluda");
  await expect(complete.locator(".next")).toHaveText("2 · Explora");
  await complete.getByRole("button", { name: "Continue" }).click();
  await expect(page.locator("#coverTitle")).toHaveText("Explora");
  await page.locator("#cover .btn.primary").click();
  await page.locator("#primary").click();
  await page.locator("#complete").getByRole("button", { name: "Continue" }).click();
  await expect(page.locator("#coverTitle")).toHaveText("Observe");
  await expect(page.locator("#coverTitle")).toHaveAttribute("lang", "en");
});

test.describe("a Spanish browser", () => {
  test.use({ locale: "es-MX" });
  test("gets the Spanish texts without asking", async ({ page, lab }) => {
    await page.goto(lab.url);
    await expect(page.locator("#lobby")).toContainText("Llegada");
    await expect(button(page)).toHaveAccessibleName("Language of the guide: Español");
  });
});

test.describe("a lab without chapters", () => {
  test.use({ noTrack: true });
  test("has no languages to choose from", async ({ page, lab }) => {
    await page.goto(lab.url);
    await expect(page.locator("#theme")).toBeVisible();
    await expect(button(page)).toHaveCount(0);
  });
});
