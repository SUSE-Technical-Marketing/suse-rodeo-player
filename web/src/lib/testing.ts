// Builders for unit tests.
import type { LabState, MoveResult } from "@/api/types";

/** Three chapters, only the first has a check; the student is working in it. */
export function labState(over: Partial<LabState>): LabState {
  const chapters = ["One", "Two", "Three"].map((name, index) => ({
    index, name, title: name, number: index + 1, difficulty: "", check: index === 0,
  }));
  return {
    lab: "a", title: "Lab", language: "en", languages: [], chapters, current: 0, entered: true, completed: [], skipped: [], readable: 0,
    busy: null, busy_seconds: 0, busy_script: null, last: null, tabs: [], guide_url: "", credentials: false,
    prepared: true, machines: [], setup: over.entered === false ? "waiting" : "done", troubleshoot: false, ...over,
  };
}

export function move(over: Partial<MoveResult>): MoveResult {
  return { action: "enter", ok: true, message: "", scripts: [], finished: 1, ...over };
}
