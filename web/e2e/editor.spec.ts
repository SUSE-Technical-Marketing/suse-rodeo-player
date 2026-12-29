// Editor tabs.
import type { Page } from "@playwright/test";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { enterLab, expect, test } from "./support/fixtures";

const entry = (page: Page, name: string) => page.locator(".tree").getByRole("button", { name, exact: true });
const code = (page: Page) => page.locator(".cm-content");
const status = (page: Page) => page.locator(".save");

async function openFile(page: Page, ...path: string[]): Promise<void> {
  await page.getByRole("tab", { name: "Editor" }).click();
  for (const name of path) await entry(page, name).click();
  await expect(code(page)).toBeVisible();
}
async function typeAtEnd(page: Page, text: string): Promise<void> {
  await code(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type(text);
}

test.describe("in the app", () => {
  test.beforeEach(async ({ page, lab }) => {
    await enterLab(page, lab);
  });

  test("shows the tree, highlights a file and saves it while typing", async ({ page, lab }) => {
    const path = join(lab.home, "project/manifests/deploy.yaml");
    await openFile(page, "manifests", "deploy.yaml");
    await expect(page.locator(".tree .entry")).toHaveText(["manifests", "deploy.yaml", "logo.png", "notes.txt", "run.sh"]);
    const colour = (text: string) => code(page).getByText(text, { exact: true }).evaluate((n) => getComputedStyle(n).color);
    expect(await colour("# The app")).not.toBe(await colour("kind"));
    await typeAtEnd(page, "paused: true");
    await expect(status(page)).toHaveText("Saved");
    await expect.poll(() => readFileSync(path, "utf8")).toBe("# The app\nkind: Deployment\nreplicas: 1\npaused: true");
  });

  test("a tag is in the file as it was typed, without a closing tag of the editor", async ({ page, lab }) => {
    const names = ["page.html", "image.svg", "app.tsx", "readme.md"];
    for (const name of names) writeFileSync(join(lab.home, "project", name), "");
    await page.getByRole("tab", { name: "Editor" }).click();
    for (const name of names) {
      await openFile(page, name);
      await expect(page.locator(".path")).toHaveText(name);
      await typeAtEnd(page, "<b>typed</b>");
      await expect(status(page)).toHaveText("Saved");
      await expect.soft(code(page), name).toHaveText("<b>typed</b>");
      await expect.poll(() => readFileSync(join(lab.home, "project", name), "utf8")).toContain("typed");
    }
  });

  test("a check sees what was typed the moment before", async ({ page, lab }) => {
    await openFile(page, "run.sh");
    let saved = false;
    let first = "";
    page.on("requestfinished", (r) => {
      if (r.method() === "PUT") saved = true;
    });
    page.on("request", (r) => {
      if (r.url().endsWith("/api/check")) first = saved ? "saved" : "check";
    });
    await typeAtEnd(page, "# last");
    await page.getByRole("button", { name: "Check my work" }).first().click();
    await expect.poll(() => first).toBe("saved");
    expect(readFileSync(join(lab.home, "project/run.sh"), "utf8")).toContain("# last");
  });

  test("a file changed in the terminal shows up on the way back", async ({ page, lab }) => {
    await openFile(page, "notes.txt");
    await page.getByRole("tab", { name: "Terminal" }).click();
    writeFileSync(join(lab.home, "project/notes.txt"), "from the terminal\n");
    writeFileSync(join(lab.home, "project/new.txt"), "");
    await page.getByRole("tab", { name: "Editor" }).click();
    await expect(code(page)).toContainText("from the terminal");
    await expect(entry(page, "new.txt")).toBeVisible();
  });

  test("a file changed under the student's hands is not overwritten", async ({ page, lab }) => {
    const path = join(lab.home, "project/notes.txt");
    await openFile(page, "notes.txt");
    writeFileSync(path, "theirs\n");
    await typeAtEnd(page, "mine");
    await expect(page.getByText("notes.txt changed on the machine")).toBeVisible();
    expect(readFileSync(path, "utf8")).toBe("theirs\n");
    await entry(page, "run.sh").click();
    await expect(page.locator(".path")).toHaveText("notes.txt");
    await page.getByRole("button", { name: "Keep mine" }).click();
    await expect(status(page)).toHaveText("Saved");
    expect(readFileSync(path, "utf8")).toBe("notes\nmine");
    writeFileSync(path, "theirs again\n");
    await typeAtEnd(page, "!");
    await page.getByRole("button", { name: "Load the machine's" }).click();
    await expect(code(page)).toHaveText("theirs again");
  });

  test("a save that fails is shown and made up for", async ({ page, lab }) => {
    await openFile(page, "notes.txt");
    let down = true;
    await page.route("**/files/file**", (r) => (down ? r.abort() : r.fallback()));
    await typeAtEnd(page, "kept");
    await expect(status(page)).toContainText("Not saved: the lab did not answer");
    down = false;
    await expect(status(page)).toHaveText("Saved", { timeout: 10_000 });
    expect(readFileSync(join(lab.home, "project/notes.txt"), "utf8")).toBe("notes\nkept");
  });

  test("a file that is not text says so", async ({ page }) => {
    await page.getByRole("tab", { name: "Editor" }).click();
    await entry(page, "logo.png").click();
    await expect(page.getByText("logo.png cannot be opened: it is not a text file.")).toBeVisible();
  });
});

test.describe("on a lab without a track", () => {
  test.use({ noTrack: true });

  test("a machine that cannot be reached is named", async ({ page, lab }) => {
    await page.goto(lab.url);
    await page.getByRole("button", { name: "Enter lab" }).click();
    await page.getByRole("tab", { name: "Away" }).click();
    await expect(page.getByText("Cannot show this folder: cannot log in to nobody@machine.invalid.")).toBeVisible({ timeout: 15_000 });
  });
});
