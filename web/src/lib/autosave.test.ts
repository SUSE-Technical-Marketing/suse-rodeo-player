import { expect, test } from "bun:test";
import { ApiError } from "@/api/client";
import { Autosave, type SaveState } from "./autosave";

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** A file on a machine that takes a moment to save. */
function setup() {
  const disk = { text: "v0", saves: [] as string[], fail: null as Error | null };
  const states: SaveState[] = [];
  const doc = new Autosave({
    version: "v0", delay: 10, retryDelay: 20,
    report: (s) => states.push(s),
    async write(text, version) {
      await wait(5);
      if (disk.fail) throw disk.fail;
      if (version !== disk.text) throw new ApiError(409, "it changed on the machine");
      disk.saves.push(text);
      return (disk.text = text);
    },
  });
  return { disk, doc, states };
}

test("saves once after a pause in typing", async () => {
  const { disk, doc, states } = setup();
  for (const t of ["a", "ab", "abc"]) doc.edit(() => t);
  expect(doc.clean).toBe(false);
  await wait(40);
  expect(disk.saves).toEqual(["abc"]);
  expect(states.at(-1)).toBe("saved");
  expect(doc.clean).toBe(true);
});

test("what is typed during a save is saved after it, from the new version", async () => {
  const { disk, doc } = setup();
  doc.edit(() => "one");
  const done = doc.flush();
  doc.edit(() => "two");
  await done;
  expect(disk.saves).toEqual(["one", "two"]);
});

test("a flush during a save waits for the newest text", async () => {
  const { disk, doc } = setup();
  doc.edit(() => "one");
  void doc.flush();
  doc.edit(() => "two");
  await doc.flush();
  expect(disk.text).toBe("two");
});

test("a failed save is tried again and loses nothing", async () => {
  const { disk, doc, states } = setup();
  disk.fail = new Error("offline");
  doc.edit(() => "kept");
  await doc.flush();
  expect(states.at(-1)).toBe("failed");
  disk.fail = null;
  await wait(50);
  expect(disk.text).toBe("kept");
});

test("a conflict stops saving until the student chooses", async () => {
  const { disk, doc, states } = setup();
  disk.text = "theirs";
  doc.edit(() => "mine");
  await doc.flush();
  expect(states.at(-1)).toBe("conflict");
  doc.edit(() => "mine!");
  await wait(40);
  expect(disk.text).toBe("theirs");
  await doc.overwrite("theirs");
  expect(disk.text).toBe("mine!");
});
