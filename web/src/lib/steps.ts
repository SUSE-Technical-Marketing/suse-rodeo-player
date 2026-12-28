import type { ChapterView, Step } from "@/api/types";
import { chapterName, plural } from "./chapters";

export function stepLabel(step: Step, index: number): string {
  return step.kind === "optional" ? "Optional" : `Step ${step.number ?? index + 1}`;
}

export function stepBadge(step: Step, index: number): string {
  return step.kind === "optional" ? "+" : String(step.number ?? index + 1);
}

/** A chapter without task headings is one step that carries the chapter's name. */
export function stepName(step: Step, chapter: ChapterView): string {
  return step.name || chapterName(chapter) || "This chapter";
}

/** Where to start: the first open task, else the first open optional step, else the top. */
export function firstOpenStep(steps: Step[], isDone: (index: number) => boolean): number {
  const task = steps.findIndex((s, i) => s.kind === "task" && !isDone(i));
  if (task >= 0) return task;
  return Math.max(0, steps.findIndex((_, i) => !isDone(i)));
}

/** "2 tasks + 1 optional" */
export function taskCount(steps: Step[]): string {
  const tasks = steps.filter((s) => s.kind === "task").length;
  const optional = steps.length - tasks;
  return plural(tasks, "task") + (optional ? ` + ${optional} optional` : "");
}
