import type { LabState } from "@/api/types";

export type NextScreen = { name: "complete"; chapter: number } | { name: "lobby" } | { name: "cover" } | null;

export interface FlowContext {
  /** A full screen is open already. */
  open: boolean;
  readingCurrent: boolean;
  lobbySeen: boolean;
  coverSeen: boolean;
}

/**
 * The screen a student cannot get past yet. The lobby waits for the track's own
 * setup, a chapter's cover for that chapter's.
 */
export function barrier(state: LabState, readingCurrent: boolean): "lobby" | "cover" | null {
  if (!state.prepared) return "lobby";
  return state.chapters.length && readingCurrent && !state.entered ? "cover" : null;
}

/** Which full screen a fresh lab state calls for; null leaves things as they are. */
export function nextScreen(prev: LabState | null, next: LabState, ctx: FlowContext): NextScreen {
  // A chapter just passed: its own screen first, the next cover follows it. The
  // same move is on that one's setup meanwhile.
  const passed = prev ? next.completed.filter((c) => !prev.completed.includes(c)) : [];
  const chapter = passed.at(-1);
  if (chapter !== undefined && (next.busy ?? next.last?.action) !== "skip") return { name: "complete", chapter };
  if (ctx.open) return null;
  if (!ctx.lobbySeen && next.current === 0 && !next.entered && !next.completed.length) return { name: "lobby" };
  const name = barrier(next, ctx.readingCurrent);
  if (name) return { name };
  if (!next.busy && next.chapters.length && ctx.readingCurrent && !ctx.coverSeen) return { name: "cover" };
  return null;
}
