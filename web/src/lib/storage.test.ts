import { expect, test } from "bun:test";
import { SafeStorage } from "./storage";

function fake(): Storage {
  const data = new Map<string, string>();
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => void data.set(k, v),
    removeItem: (k: string) => void data.delete(k),
  } as Storage;
}

test("values survive in the browser's storage", () => {
  const backing = fake();
  new SafeStorage(() => backing).set("a", "1");
  expect(new SafeStorage(() => backing).get("a")).toBe("1");
});

test("blocked storage falls back to memory", () => {
  const s = new SafeStorage(() => { throw new Error("blocked"); });
  s.set("a", "1");
  expect(s.get("a")).toBe("1");
  s.set("a", null);
  expect(s.get("a")).toBeNull();
});

test("a full storage does not bring back the old value", () => {
  const backing = fake();
  backing.setItem("a", "old");
  backing.setItem = () => { throw new Error("quota"); };
  const s = new SafeStorage(() => backing);
  s.set("a", "new");
  expect(s.get("a")).toBe("new");
});

test("a missing number is not zero", () => {
  const backing = fake();
  const s = new SafeStorage(() => backing);
  expect(s.integer("n")).toBeNull();
  s.set("n", "0");
  expect(s.integer("n")).toBe(0);
  s.set("n", "x");
  expect(s.integer("n")).toBeNull();
});
