import type { Action, ChapterSummary, LabState, ScriptLog, ScriptResult } from "@/api/types";

export type ChapterStatus = "done" | "current" | "ahead";

export const STATUS_HINT: Record<ChapterStatus, string> = {
  done: "passed",
  current: "you are here",
  ahead: "skip to here",
};

export function plural(n: number, noun: string): string {
  return `${n} ${noun}${n === 1 ? "" : "s"}`;
}

export function chapterName(c: Pick<ChapterSummary, "name" | "title">): string {
  return c.name || c.title;
}

export function chapterStatus(state: LabState, index: number): ChapterStatus {
  if (index === state.current) return "current";
  return state.completed.includes(index) || index <= state.readable ? "done" : "ahead";
}

export function trackDone(state: LabState): boolean {
  return state.completed.includes(state.chapters.length - 1);
}

export interface PrimaryAction {
  label: string;
  action: Action | null;
}

/** The one action that moves the lab on from where it is. */
export function primaryAction(state: LabState): PrimaryAction {
  if (trackDone(state)) return { label: "Track complete", action: null };
  if (!state.entered) {
    const retry = state.last?.action === "enter" && !state.last.ok;
    return { label: retry ? "Retry chapter setup" : `Start chapter ${state.current + 1}`, action: "enter" };
  }
  if (state.chapters[state.current]?.check) return { label: "Check my work", action: "check" };
  const last = state.current === state.chapters.length - 1;
  return { label: last ? "Finish the track" : "Next chapter", action: "next" };
}

const BUSY: Record<Action, string> = {
  prepare: "Setting up the lab",
  enter: "Setting up the chapter",
  check: "Checking your work",
  next: "Moving on",
  skip: "Skipping ahead",
};

/** In place of a chapter: a script of the track itself. */
const WHOLE_TRACK = -1;

/**
 * What the lab is doing, or "" when idle. A passed check goes on to run the
 * cleanup and the next chapter's setup under the same move; say so.
 */
export function busyLabel(state: LabState): string {
  if (!state.busy) return "";
  const script = state.busy_script;
  if (script?.chapter === WHOLE_TRACK) return "Setting up the lab";
  if ((state.busy === "check" || state.busy === "next") && script && script.kind !== "check") {
    const passed = state.busy === "check" ? "Check passed. " : "";
    const doing = script.kind === "setup" ? "Setting up" : "Wrapping up";
    return `${passed}${doing} chapter ${script.chapter + 1}`;
  }
  return BUSY[state.busy];
}

const KIND = { setup: "setup", check: "check", solve: "solution", cleanup: "cleanup" } as const;

/** Which script a log is of. */
export function logName(log: Pick<ScriptLog, "chapter" | "kind" | "machine">): string {
  const of = log.chapter === WHOLE_TRACK ? "Lab" : `Chapter ${log.chapter + 1}`;
  return `${of} ${KIND[log.kind]} on ${log.machine}`;
}

const didFail = (s: ScriptResult) => s.exit !== 0 || s.timed_out;

export interface FailedCheck {
  /** Tells one finished check from the next. */
  key: string;
  output: string;
  timedOut: boolean;
}

/** The last check, when it ran and did not pass. */
export function failedCheck(state: LabState): FailedCheck | null {
  const { last } = state;
  if (state.busy || !last || last.ok || last.action !== "check") return null;
  const failed = last.scripts.filter((s) => s.kind === "check" && didFail(s));
  if (!failed.length) return null;
  // Whoever checks several machines wants to know which one is not right yet.
  const several = last.scripts.filter((s) => s.kind === "check").length > 1;
  const output = failed.map((s) => (several ? `${s.machine || "Lab host"}:\n` : "") + (s.output ?? "")).join("\n");
  return { key: `check:${last.finished}`, output, timedOut: failed.some((s) => s.timed_out) };
}

/** Why the last move did not finish, for anything but a check the student failed. */
export function moveFailure(state: LabState): string {
  const { last } = state;
  if (state.busy || !last || last.ok || failedCheck(state)) return "";
  const scripts = last.scripts
    .filter(didFail)
    .map((s) => `The ${s.kind} script${s.machine && ` on ${s.machine}`} ${s.timed_out ? "timed out" : `exited with ${s.exit}`}.`);
  const message = last.message && `${last.message[0]!.toUpperCase()}${last.message.slice(1)}.`;
  return [message, ...scripts].filter(Boolean).join(" ") || "Something went wrong on the lab.";
}
