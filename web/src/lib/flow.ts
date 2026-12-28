import type { LabState } from "@/api/types";

export type NextScreen = { name: "complete"; chapter: number } | { name: "lobby" } | { name: "cover" } | null;

export interface FlowContext {
  /** A full screen is open already. */
  open: boolean;
  readingCurrent: boolean;
  lobbySeen: boolean;
  coverSeen: boolean;
}

/** Which full screen a fresh lab state calls for; null leaves things as they are. */
export function nextScreen(prev: LabState | null, next: LabState, ctx: FlowContext): NextScreen {
  if (next.busy) return null;
  // A chapter just passed: its own screen first, the next cover follows it.
  const passed = prev ? next.completed.filter((c) => !prev.completed.includes(c)) : [];
  const chapter = passed.at(-1);
  if (chapter !== undefined && next.last?.ok && next.last.action !== "skip") return { name: "complete", chapter };
  if (ctx.open) return null;
  if (!ctx.lobbySeen && next.current === 0 && !next.entered && !next.completed.length) return { name: "lobby" };
  if (next.chapters.length && ctx.readingCurrent && !ctx.coverSeen) return { name: "cover" };
  return null;
}
