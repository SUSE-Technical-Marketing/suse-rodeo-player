import { expect, test } from "bun:test";
import { nextScreen } from "./flow";
import { labState, move } from "./testing";

const fresh = { open: false, readingCurrent: true, lobbySeen: false, coverSeen: false };
const settled = { ...fresh, lobbySeen: true, coverSeen: true };

test("the first visit starts in the lobby, once", () => {
  const s = labState({ entered: false });
  expect(nextScreen(null, s, fresh)).toEqual({ name: "lobby" });
  expect(nextScreen(null, s, { ...fresh, lobbySeen: true })).toEqual({ name: "cover" });
  expect(nextScreen(null, s, settled)).toBeNull();
});

test("a lab in progress skips the lobby on a new browser", () => {
  expect(nextScreen(null, labState({ current: 1, completed: [0] }), fresh)).toEqual({ name: "cover" });
});

test("a passed chapter shows its own screen, even over another one", () => {
  const next = labState({ current: 1, completed: [0], last: move({ action: "check" }) });
  expect(nextScreen(labState({}), next, { ...settled, open: true })).toEqual({ name: "complete", chapter: 0 });
});

test("a skipped chapter, or one whose follow-up failed, goes to the next cover", () => {
  for (const last of [move({ action: "skip" }), move({ action: "check", ok: false })]) {
    const next = labState({ current: 1, completed: [0], last });
    expect(nextScreen(labState({}), next, { ...fresh, lobbySeen: true })).toEqual({ name: "cover" });
  }
});

test("nothing opens while the lab is busy, over an open screen or for an older chapter", () => {
  expect(nextScreen(null, labState({ busy: "enter" }), fresh)).toBeNull();
  expect(nextScreen(null, labState({}), { ...fresh, open: true })).toBeNull();
  expect(nextScreen(null, labState({ current: 1, completed: [0] }), { ...fresh, readingCurrent: false })).toBeNull();
});

test("a lab without a track has a lobby and no covers", () => {
  const s = labState({ chapters: [], entered: false });
  expect(nextScreen(null, s, fresh)).toEqual({ name: "lobby" });
  expect(nextScreen(null, s, { ...fresh, lobbySeen: true })).toBeNull();
});
