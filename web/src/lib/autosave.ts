import { ApiError } from "@/api/client";

/** `conflict`: the file changed on the machine, so saving waits for the student's choice. */
export type SaveState = "saved" | "unsaved" | "saving" | "failed" | "conflict";

export interface AutosaveOptions {
  version: string;
  write(text: string, version: string): Promise<string>;
  report(state: SaveState, problem: string): void;
  /** Quiet time after the last keystroke. */
  delay?: number;
  retryDelay?: number;
}

/** Saves one file as it is edited: one save at a time, always the newest text. */
export class Autosave {
  version: string;
  state: SaveState = "saved";
  private unsaved: (() => string) | null = null;
  private running: Promise<void> | null = null;
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly options: AutosaveOptions) {
    this.version = options.version;
  }

  get clean(): boolean {
    return !this.unsaved && !this.running;
  }

  /** `text` is only called when it is time to save. */
  edit(text: () => string): void {
    this.unsaved = text;
    if (this.state === "conflict") return;
    if (!this.running) this.set("unsaved");
    this.schedule(this.options.delay ?? 800);
  }

  /** Save now. Settles when everything typed so far is saved or cannot be. */
  flush(): Promise<void> {
    clearTimeout(this.timer);
    if (this.state === "conflict") return Promise.resolve();
    this.running ??= this.save().finally(() => (this.running = null));
    return this.running;
  }

  /** After a conflict: save over what is on the machine, which is now at `version`. */
  overwrite(version: string): Promise<void> {
    this.version = version;
    this.set("unsaved");
    return this.flush();
  }

  /** Forget what is unsaved. */
  stop(): void {
    clearTimeout(this.timer);
    this.unsaved = null;
  }

  private async save(): Promise<void> {
    while (this.unsaved) {
      const text = this.unsaved;
      this.unsaved = null;
      this.set("saving");
      try {
        this.version = await this.options.write(text(), this.version);
      } catch (e) {
        this.unsaved ??= text;
        const conflict = e instanceof ApiError && e.status === 409;
        this.set(conflict ? "conflict" : "failed", e instanceof ApiError ? e.message : "the lab did not answer");
        if (!conflict) this.schedule(this.options.retryDelay ?? 5_000);
        return;
      }
    }
    this.set("saved");
  }

  private schedule(delay: number): void {
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.flush(), delay);
  }

  private set(state: SaveState, problem = ""): void {
    this.state = state;
    this.options.report(state, problem);
  }
}
