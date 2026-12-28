import { expect, test } from "bun:test";
import type { Step } from "@/api/types";
import { firstOpenStep, stepBadge, stepLabel, taskCount } from "./steps";

const task = (number: number | null): Step => ({ kind: "task", name: "", number, sections: [] });
const optional: Step = { kind: "optional", name: "", number: null, sections: [] };
const done = (...d: number[]) => (i: number) => d.includes(i);

test("a chapter starts on its first open task, before optional steps", () => {
  const steps = [optional, task(1), task(2)];
  expect(firstOpenStep(steps, done())).toBe(1);
  expect(firstOpenStep(steps, done(1))).toBe(2);
  expect(firstOpenStep(steps, done(1, 2))).toBe(0);
  expect(firstOpenStep(steps, done(0, 1, 2))).toBe(0);
});

test("steps are labelled by the track's own numbers", () => {
  expect(stepLabel(task(4), 0)).toBe("Step 4");
  expect(stepLabel(task(null), 1)).toBe("Step 2");
  expect(stepBadge(optional, 0)).toBe("+");
  expect(taskCount([task(1)])).toBe("1 task");
  expect(taskCount([task(1), task(2), optional])).toBe("2 tasks + 1 optional");
});
