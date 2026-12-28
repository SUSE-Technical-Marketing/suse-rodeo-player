import { expect, test } from "bun:test";
import { hasStarted } from "./terminal";

const terminal = (cursorX: number, cursorY: number) => ({ paste() {}, focus() {}, buffer: { active: { cursorX, cursorY } } });

test("a terminal has started once the shell printed something, and stays started", () => {
  const term = terminal(0, 0);
  expect(hasStarted(term)).toBe(false);
  term.buffer.active.cursorX = 8;
  expect(hasStarted(term)).toBe(true);
  term.buffer.active.cursorX = 0;
  expect(hasStarted(term)).toBe(true);
});

test("a terminal that does not tell is taken as started", () => {
  expect(hasStarted({ paste() {}, focus() {} })).toBe(true);
});
