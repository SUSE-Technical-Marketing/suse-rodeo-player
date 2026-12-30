import type { Page } from "@playwright/test";
import { statSync, writeFileSync } from "node:fs";
import { enterLab, expect, HOME, openTab, read, REMOTE, Terminal, test } from "./lab";

const editor = (page: Page, tab: string) => page.getByRole("group", { name: tab });
const openFile = (page: Page, tab: string, name: string) => editor(page, tab).getByRole("button", { name, exact: true }).click();

async function typeAtEnd(page: Page, tab: string, text: string): Promise<void> {
  await editor(page, tab).locator(".cm-content").click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type(text);
}

for (const { where, tab, folder, file } of [
  { where: "on the lab host", tab: "Editor", folder: `${HOME}/project`, file: "app.yaml" },
  { where: "on another machine, over SSH", tab: "Remote", folder: REMOTE, file: "site.conf" },
]) {
  test(`a file ${where} saves itself, and never over someone else's change`, async ({ page }) => {
    const path = `${folder}/${file}`;
    const before = statSync(path);
    await enterLab(page);
    await openTab(page, tab);
    await openFile(page, tab, file);
    await typeAtEnd(page, tab, "typed: here");
    await expect.poll(() => read(path)).toContain("typed: here");
    await expect(editor(page, tab).locator(".save")).toHaveText("Saved");
    expect(statSync(path)).toMatchObject({ uid: before.uid, gid: before.gid, mode: before.mode });

    writeFileSync(path, "theirs\n");
    await page.keyboard.type("!");
    await expect(editor(page, tab).getByText("changed on the machine")).toBeVisible();
    expect(read(path)).toBe("theirs\n");
    await editor(page, tab).getByRole("button", { name: "Load the machine's" }).click();
    await expect(editor(page, tab).locator(".cm-content")).toHaveText(/theirs/);
  });
}

test("terminal and editor see each other's work at once", async ({ page }) => {
  await enterLab(page);
  const terminal = new Terminal(page);
  await terminal.ready();
  await terminal.run("echo one > project/made.sh");
  await expect.poll(() => read(`${HOME}/project/made.sh`)).toBe("one\n");
  await openTab(page, "Editor");
  await openFile(page, "Editor", "made.sh");
  await typeAtEnd(page, "Editor", "two");
  await openTab(page, "Terminal"); // leaving the tab saves
  await terminal.run("cp project/made.sh project/copy");
  await expect.poll(() => read(`${HOME}/project/copy`)).toBe("one\ntwo");
});

test("the editor is root's, like the terminals, and leaves a file its owner", async ({ page }) => {
  await enterLab(page);
  await openTab(page, "Editor");
  await openFile(page, "Editor", "secret");
  await expect(editor(page, "Editor").locator(".cm-content")).toHaveText(/root's/);
});
