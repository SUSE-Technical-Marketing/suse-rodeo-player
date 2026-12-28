import { test as base, expect, type Page } from "@playwright/test";
import { spawn, type ChildProcess } from "node:child_process";
import { chmodSync, chownSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";

const OUT = process.env["OUT"]!;
const PLAYER_BIN = process.env["PLAYER"]!;
const STUDENT = 1000;

export const PLAYER = "https://127-0-0-1.sslip.io";
export const HARVESTER = "https://hv.127-0-0-1.sslip.io";
export const HOME = "/srv/student";
export const REMOTE = "/srv/remote";

/** The link a student is given. */
export const labLink = () => `${PLAYER}/enter?t=${JSON.parse(readFileSync(`${OUT}/auth.json`, "utf8")).token}`;
/** A file's text, or "" while it does not exist: for expect.poll. */
export const read = (path: string) => (existsSync(path) ? readFileSync(path, "utf8") : "");

class Player {
  private child: ChildProcess | undefined;

  async start(): Promise<void> {
    this.child = spawn(PLAYER_BIN, ["serve", "--config", `${OUT}/config.json`], { stdio: "ignore" });
    await expect(async () => expect((await fetch("http://127.0.0.1:8680/healthz")).ok).toBe(true)).toPass({ timeout: 15_000 });
  }

  async stop(): Promise<void> {
    const child = this.child;
    if (!child || child.exitCode !== null || child.signalCode) return;
    const gone = new Promise((done) => child.once("exit", done));
    child.kill("SIGKILL");
    await gone;
  }
}

/** A lab nobody has worked in yet. The home itself stays: the terminal runs in it. */
function freshLab(): void {
  rmSync(`${OUT}/state`, { recursive: true, force: true });
  mkdirSync(`${OUT}/state`);
  for (const name of readdirSync(HOME)) if (name !== ".ssh") rmSync(`${HOME}/${name}`, { recursive: true });
  mkdirSync(`${HOME}/project`);
  writeFileSync(`${HOME}/project/app.yaml`, "kind: Deployment\nreplicas: 1 # one\n");
  for (const path of [`${HOME}/project`, `${HOME}/project/app.yaml`]) chownSync(path, STUDENT, STUDENT);
  writeFileSync(`${HOME}/project/secret`, "root's\n"); // stays root's
  chmodSync(`${HOME}/project/secret`, 0o600);
  writeFileSync(`${REMOTE}/site.conf`, "# site\nport = 80\n");
}

export const test = base.extend<{ player: Player }>({
  player: [
    async ({}, use) => {
      freshLab();
      const player = new Player();
      await player.start();
      await use(player);
      await player.stop();
    },
    { auto: true },
  ],
  page: async ({ page }, use) => {
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (m) => {
      if (/Content Security Policy|Refused to/.test(m.text())) errors.push(m.text());
    });
    await use(page);
    expect(errors, "uncaught errors and refused content").toEqual([]);
  },
});

/** From the lab link to the working view of chapter 1. */
export async function enterLab(page: Page): Promise<void> {
  await page.goto(labLink());
  await expect(page).toHaveURL(`${PLAYER}/`);
  await page.getByRole("button", { name: "Enter lab" }).click();
  await page.getByRole("button", { name: "Start mission" }).click();
  await expect(page.getByRole("button", { name: "Check my work" }).first()).toBeEnabled();
}

export const openTab = (page: Page, name: string) => page.getByRole("tab", { name }).click();

export async function openStep(page: Page, name: string) {
  const card = page.locator(".step", { hasText: name });
  if (!(await card.getAttribute("class"))!.split(" ").includes("open")) await card.locator(".stephead").click();
  return card;
}

/** The real terminal: ttyd's page in the Terminal tab. */
export class Terminal {
  readonly frame;

  constructor(private readonly page: Page) {
    this.frame = page.frameLocator("iframe[title=Terminal]");
  }

  /** Everything in the terminal's buffer, scrolled away or not. */
  text(): Promise<string> {
    return this.frame.locator("body").evaluate(() => {
      const buffer = (window as unknown as XtermWindow).term.buffer.active;
      return Array.from({ length: buffer.length }, (_, i) => buffer.getLine(i)?.translateToString(true) ?? "").join("\n");
    });
  }

  /** Lines that are exactly one of these, in order: output, not the commands that gave it. */
  async output(...wanted: string[]): Promise<string[]> {
    return (await this.text()).split("\n").map((l) => l.trim()).filter((l) => wanted.includes(l));
  }

  columns(): Promise<number> {
    return this.frame.locator("body").evaluate(() => (window as unknown as XtermWindow).term.cols);
  }

  async ready(): Promise<void> {
    await expect(this.frame.locator(".xterm")).toBeVisible();
    await expect.poll(() => this.text(), { message: "a shell prompt" }).toMatch(/[$#>]/);
  }

  async run(command: string): Promise<void> {
    await this.frame.locator(".xterm-helper-textarea").focus();
    await this.page.keyboard.type(`${command}\n`);
  }
}

interface XtermWindow {
  term: { cols: number; buffer: { active: { length: number; getLine(i: number): { translateToString(trim: boolean): string } | undefined } } };
}

export { expect };
