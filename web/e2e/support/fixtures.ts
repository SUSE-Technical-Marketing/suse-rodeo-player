import { test as base, expect, type Page } from "@playwright/test";
import { rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { startBackend, type Backend } from "./backend";

interface Lab extends Backend {
  /** Create a file the sample track's scripts look for. */
  touch(name: "solved" | "slow" | "break-setup"): void;
  remove(name: "break-setup"): void;
  state(): Promise<{ current: number; completed: number[]; skipped: number[]; entered: boolean; busy: string | null }>;
}

interface Options {
  /** A lab without chapters. */
  noTrack: boolean;
}

/** A stand-in for ttyd: the same `window.term` the paste button talks to. */
const TERMINAL = `<!doctype html><title>terminal</title><pre id="out"></pre><script>
  window.loads = 1;
  window.term = { paste: (t) => { document.getElementById("out").textContent += t; }, focus() {} };
</script>`;

export async function serveTabs(page: Page): Promise<void> {
  await page.route("**/terminal/", (r) => r.fulfill({ contentType: "text/html", body: TERMINAL }));
  await page.route("**/product/", (r) => r.fulfill({ contentType: "text/html", body: "<h1>Product page</h1>" }));
}

export const test = base.extend<Options & { lab: Lab }>({
  noTrack: [false, { option: true }],
  lab: async ({ noTrack }, use) => {
    const b = await startBackend({ noTrack });
    await use({
      ...b,
      touch: (name) => writeFileSync(join(b.home, name), ""),
      remove: (name) => rmSync(join(b.home, name)),
      state: async () => (await fetch(`${b.url}/api/state`)).json(),
    });
    b.stop();
    rmSync(b.home, { recursive: true, force: true });
  },
  page: async ({ page, lab }, use) => {
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await serveTabs(page);
    // Caddy's part in a real lab.
    await page.route("**/files/**", async (r) => {
      const { pathname, search } = new URL(r.request().url());
      const answer = await r.fetch({ url: lab.filesUrl + pathname + search }).catch(() => null);
      await (answer ? r.fulfill({ response: answer }) : r.abort()).catch(() => {}); // the page may be gone
    });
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
