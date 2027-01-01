// Runs the player on a sample lab; `mise run backend` runs this file directly.
import { spawn, spawnSync, type ChildProcess } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const PLAYER = process.env["PLAYER"] ?? join(here, "../../../bin/suse-rodeo-player");

export interface Backend {
  url: string;
  /** The terminal and the files. */
  studentUrl: string;
  /** Files in here steer the sample track's scripts: solved, slow, break-setup. */
  home: string;
  /** A lab reset at the same address. */
  startOver(): Promise<void>;
  stop(): void;
}

interface Options {
  /** A lab without chapters. */
  noTrack?: boolean;
  /** Another track than the sample, and the lab's name. */
  track?: string;
  title?: string;
  /** The track's own setup, as a bash script. */
  setup?: string;
  /** Root shells and logs. */
  troubleshoot?: boolean;
  /** What the lab's health asks, by tab. */
  probes?: Record<string, string>;
  /** 0 picks a free port. */
  port?: number;
  studentPort?: number;
}

/** What an installer would put on the lab host. */
function prepare(home: string, { noTrack = false, track = join(here, "../track"), title = "Sample Rodeo", probes = {}, port = 0, setup = "", troubleshoot = false }: Options): string {
  const file = (name: string, text: string | Uint8Array) => {
    mkdirSync(dirname(join(home, name)), { recursive: true });
    writeFileSync(join(home, name), text);
    return join(home, name);
  };
  file("project/manifests/deploy.yaml", "# The app\nkind: Deployment\nreplicas: 1\n");
  file("project/run.sh", "#!/bin/bash\necho hello\n");
  file("project/notes.txt", "notes\n");
  file("project/logo.png", Uint8Array.of(0x89, 0x50, 0x4e, 0x47, 0));
  mkdirSync(join(home, "empty"));
  if (setup) {
    cpSync(track, join(home, "track"), { recursive: true });
    file("track/track_scripts/setup-kvm-host", setup);
    track = join(home, "track");
  }
  const config = file("config.json", JSON.stringify({
    title,
    probes,
    port,
    home,
    kubeconfig: "",
    track: !noTrack,
    track_scripts: !!setup,
    troubleshoot,
    track_dir: noTrack ? join(home, "empty") : track,
    state_dir: join(home, "state"),
    credentials_file: file("credentials.json", JSON.stringify([{ label: "Product", user: "admin", password: "pw-123" }])),
    credential_variables: [{ label: "Shop", user: "SHOP_USER", password: "SHOP_PASSWORD" }], // chapter 2 sets them
    guide_url: noTrack ? "https://example.com/guide" : "",
    machines: { away: { student: "nobody@machine.invalid" } },
    tab_urls: { "8443": "/product/", "8080": "/website/", "rancher.kvm-host:443": "/rancher/" },
    lab_tabs: [
      { title: "Product", type: "service", port: 8443 },
      { title: "Terminal", type: "terminal" },
      { title: "Editor", type: "code", path: "~/project" },
      { title: "Away", type: "code", hostname: "away", path: "/" },
    ],
  }));
  const set = spawnSync(PLAYER, ["set", "--config", config], { input: JSON.stringify({ LAB_PASSWORD: "p&ss<word>" }), encoding: "utf8" });
  if (set.status !== 0) throw new Error(`cannot run ${PLAYER} (mise run build): ${set.error ?? set.stderr}`);
  return config;
}

/** Starts one of the player's services, and waits for its address. */
async function start(home: string, args: string[]): Promise<{ url: string; child: ChildProcess }> {
  const child = spawn(PLAYER, args, { env: { ...process.env, HOME: home }, stdio: ["ignore", "pipe", "inherit"] });
  const url = await new Promise<string>((resolve, reject) => {
    createInterface({ input: child.stdout! }).once("line", (line) => resolve(line.replace("listening on ", "")));
    child.once("error", reject);
    child.once("exit", (code) => reject(new Error(`${args[0]} ended with ${code}`)));
  });
  return { url, child };
}

export async function startBackend(options: Options = {}): Promise<Backend> {
  const home = mkdtempSync(join(tmpdir(), "rodeo-player-"));
  const config = prepare(home, options);
  const [first, student] = await Promise.all([
    start(home, ["serve", "--config", config]),
    start(home, ["student", "--port", String(options.studentPort ?? 0)]),
  ]);
  let page = first;
  return {
    url: page.url,
    studentUrl: student.url,
    home,
    async startOver() {
      const gone = new Promise((done) => page.child.once("exit", done));
      page.child.kill();
      await gone;
      rmSync(join(home, "state/state.json"));
      const port = Number(new URL(page.url).port);
      writeFileSync(config, JSON.stringify({ ...JSON.parse(readFileSync(config, "utf8")), port }));
      page = await start(home, ["serve", "--config", config]);
    },
    stop() {
      page.child.kill();
      student.child.kill();
    },
  };
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const lab = await startBackend({ port: 8680, studentPort: 7682, noTrack: process.argv.includes("--no-track") });
  console.log(`The lab's API is on ${lab.url} (its home: ${lab.home}). Open the page with \`mise run dev\`.`);
  for (const signal of ["SIGINT", "SIGTERM"] as const)
    process.once(signal, () => {
      lab.stop();
      process.exit(0);
    });
}
