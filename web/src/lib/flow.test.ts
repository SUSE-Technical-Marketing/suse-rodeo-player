import { expect, test } from "bun:test";
import { barrier, nextScreen } from "./flow";
import { labState, move } from "./testing";

const fresh = { open: false, readingCurrent: true, lobbySeen: false, coverSeen: false };
const settled = { ...fresh, lobbySeen: true, coverSeen: true };

test("the first visit starts in the lobby, once", () => {
  const s = labState({ entered: false });
  expect(nextScreen(null, s, fresh)).toEqual({ name: "lobby" });
  expect(nextScreen(null, s, { ...fresh, lobbySeen: true })).toEqual({ name: "cover" });
});

test("nobody gets past the lobby before the lab's setup, or past a cover before the chapter's", () => {
  const unprepared = labState({ prepared: false, entered: false });
  const entering = labState({ busy: "enter", entered: false, setup: "running" });
  expect(nextScreen(null, unprepared, settled)).toEqual({ name: "lobby" });
  expect(nextScreen(null, entering, settled)).toEqual({ name: "cover" });
  expect(nextScreen(null, labState({ entered: false, setup: "failed" }), settled)).toEqual({ name: "cover" });
  expect(nextScreen(null, labState({}), settled)).toBeNull();
  expect(barrier(entering, false)).toBeNull(); // an older chapter can be read again
  expect(barrier(labState({ chapters: [], entered: false }), false)).toBeNull();
});

test("a lab in progress skips the lobby on a new browser", () => {
  expect(nextScreen(null, labState({ current: 1, completed: [0] }), fresh)).toEqual({ name: "cover" });
});

test("a passed chapter shows its own screen, even over another one", () => {
  const next = labState({ current: 1, completed: [0], last: move({ action: "check" }) });
  expect(nextScreen(labState({}), next, { ...settled, open: true })).toEqual({ name: "complete", chapter: 0 });
});

test("it does so at once, not after the next chapter's setup, and also when that failed", () => {
  const after = { current: 1, completed: [0], entered: false };
  for (const next of [labState({ ...after, busy: "check" }), labState({ ...after, last: move({ action: "check", ok: false }) })])
    expect(nextScreen(labState({}), next, settled)).toEqual({ name: "complete", chapter: 0 });
});

test("a skipped chapter goes to the next cover", () => {
  for (const over of [{ last: move({ action: "skip" }) }, { busy: "skip", entered: false } as const]) {
    const next = labState({ current: 1, completed: [0], ...over });
    expect(nextScreen(labState({}), next, { ...fresh, lobbySeen: true })).toEqual({ name: "cover" });
  }
});

test("nothing opens while the lab is busy, over an open screen or for an older chapter", () => {
  expect(nextScreen(null, labState({ busy: "check" }), { ...fresh, lobbySeen: true })).toBeNull();
  expect(nextScreen(null, labState({}), { ...fresh, open: true })).toBeNull();
  expect(nextScreen(null, labState({ current: 1, completed: [0] }), { ...fresh, readingCurrent: false })).toBeNull();
});

test("a lab without a track has a lobby and no covers", () => {
  const s = labState({ chapters: [], entered: false });
  expect(nextScreen(null, s, fresh)).toEqual({ name: "lobby" });
  expect(nextScreen(null, s, { ...fresh, lobbySeen: true })).toBeNull();
});
