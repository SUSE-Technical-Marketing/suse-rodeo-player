import { test as base, expect, type Page } from "@playwright/test";
import { rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { startBackend, type Backend } from "./backend";

interface Lab extends Backend {
  /** Create a file the sample track's scripts look for. */
  touch(name: "solved" | "slow" | "break-setup" | "go"): void;
  remove(name: "break-setup"): void;
  state(): Promise<{ current: number; completed: number[]; skipped: number[]; entered: boolean; busy: string | null }>;
}

interface Options {
  /** A lab without chapters. */
  noTrack: boolean;
  /** The track's own setup, as a bash script. */
  setup: string;
  /** Root shells and logs. */
  troubleshoot: boolean;
}

/** The front door's part in a real lab: the terminal and the files on the page's own address. */
export async function serveTabs(page: Page, lab: Backend): Promise<void> {
  await page.route("**/product/", (r) => r.fulfill({ contentType: "text/html", body: "<h1>Product page</h1>" }));
  await page.route(/^http:\/\/[^/]+\/files\//, async (r) => {
    const { pathname, search } = new URL(r.request().url());
    const answer = await r.fetch({ url: lab.studentUrl + pathname + search }).catch(() => null);
    await (answer ? r.fulfill({ response: answer }) : r.abort()).catch(() => {}); // the page may be gone
  });
  await page.routeWebSocket(/^ws:\/\/[^/]+\/terminal\?/, (browser) => {
    const { pathname, search } = new URL(browser.url());
    const shell = new WebSocket(lab.studentUrl.replace("http", "ws") + pathname + search);
    shell.binaryType = "arraybuffer";
    const early: (string | Uint8Array<ArrayBuffer>)[] = [];
    browser.onMessage((message) => {
      const m = typeof message === "string" ? message : new Uint8Array(message);
      if (shell.readyState === WebSocket.OPEN) shell.send(m);
      else early.push(m);
    });
    browser.onClose(() => shell.close());
    shell.onopen = () => early.forEach((m) => shell.send(m));
    shell.onmessage = (e) => browser.send(typeof e.data === "string" ? e.data : Buffer.from(e.data));
    shell.onclose = (e) => void browser.close({ code: e.code === 1000 ? 1000 : 4000 });
  });
}

export const test = base.extend<Options & { lab: Lab }>({
  noTrack: [false, { option: true }],
  setup: ["", { option: true }],
  troubleshoot: [false, { option: true }],
  lab: async ({ noTrack, setup, troubleshoot }, use) => {
    const b = await startBackend({ noTrack, setup, troubleshoot });
    await use({
      ...b,
      touch: (name) => writeFileSync(join(b.home, name), ""),
      remove: (name) => rmSync(join(b.home, name)),
      state: async () => (await fetch(`${b.url}/api/state`)).json(),
    });
    b.stop();
    // The shell may still be writing its history there.
    rmSync(b.home, { recursive: true, force: true, maxRetries: 10, retryDelay: 50 });
  },
  page: async ({ page, lab }, use) => {
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await serveTabs(page, lab);
    await use(page);
    expect(errors, "uncaught errors in the page").toEqual([]);
  },
});

/** From the first visit to the working view of chapter 1. */
export async function enterLab(page: Page, lab: Lab): Promise<void> {
  await page.goto(lab.url);
  await page.getByRole("button", { name: "Enter lab" }).click();
  await page.getByRole("button", { name: "Start mission" }).click();
  await expect(page.getByRole("button", { name: "Check my work" }).first()).toBeEnabled();
}

/** What the terminal shows. */
export const screen = (page: Page) => page.getByRole("group", { name: "Terminal" }).locator(".xterm-rows");
/** Type a command at the terminal's prompt. */
export async function run(page: Page, command: string): Promise<void> {
  await expect(screen(page)).toContainText(/[$#>]/);
  await page.getByRole("textbox", { name: "Terminal input" }).focus();
  await page.keyboard.type(`${command}\n`);
}

export const step = (page: Page, name: string) => page.locator(".step", { hasText: name });
/** Open a step's card, whichever one the page starts on. */
export async function goToStep(page: Page, name: string): Promise<void> {
  const card = step(page, name);
  if (!(await card.getAttribute("class"))!.split(" ").includes("open")) await card.locator(".stephead").click();
  await expect(card).toHaveClass(/\bopen\b/);
}
export const openStep = (page: Page) => page.locator(".step.open .sname");
export const where = (page: Page) => page.locator("#where");

export { expect };
