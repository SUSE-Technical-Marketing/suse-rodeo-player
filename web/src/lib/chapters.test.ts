import { describe, expect, test } from "bun:test";
import { busyLabel, chapterStatus, failedCheck, moveFailure, plural, primaryAction } from "./chapters";
import { labState, move } from "./testing";

test("counts read as English", () => {
  expect(plural(1, "chapter")).toBe("1 chapter");
  expect(plural(0, "task")).toBe("0 tasks");
});

test("a chapter is done, current or ahead", () => {
  const s = labState({ current: 1, completed: [0], readable: 1 });
  expect([0, 1, 2].map((i) => chapterStatus(s, i))).toEqual(["done", "current", "ahead"]);
});

describe("the primary action", () => {
  test("starts, checks, moves on and finishes", () => {
    expect(primaryAction(labState({ entered: false }))).toEqual({ label: "Start chapter 1", action: "enter" });
    expect(primaryAction(labState({}))).toEqual({ label: "Check my work", action: "check" });
    expect(primaryAction(labState({ current: 1 }))).toEqual({ label: "Next chapter", action: "next" });
    expect(primaryAction(labState({ current: 2 }))).toEqual({ label: "Finish the track", action: "next" });
    expect(primaryAction(labState({ current: 2, completed: [0, 1, 2] })).action).toBeNull();
  });
  test("offers a retry after a failed setup", () => {
    expect(primaryAction(labState({ entered: false, last: move({ action: "enter", ok: false }) })).label).toBe("Retry chapter setup");
  });
});

test("a passed check that sets up the next chapter no longer says it is checking", () => {
  expect(busyLabel(labState({ busy: "check" }))).toBe("Checking your work");
  expect(busyLabel(labState({ busy: "check", busy_script: { chapter: 1, kind: "setup" } }))).toBe("Check passed. Setting up chapter 2");
  expect(busyLabel(labState({ busy: "next", busy_script: { chapter: 0, kind: "cleanup" } }))).toBe("Wrapping up chapter 1");
  expect(busyLabel(labState({ busy: "enter", busy_script: { chapter: -1, kind: "setup" } }))).toBe("Setting up the lab");
});

describe("a move that did not work", () => {
  const script = { kind: "check", machine: "", exit: 1, timed_out: false, seconds: 1, output: "missing" } as const;

  test("a failed check is explained with its output", () => {
    const s = labState({ last: move({ action: "check", ok: false, scripts: [script], finished: 7 }) });
    expect(failedCheck(s)).toEqual({ key: "check:7", output: "missing", timedOut: false });
    expect(moveFailure(s)).toBe("");
  });
  test("a check that passed before a broken setup is not a failed check", () => {
    const scripts = [{ ...script, exit: 0 }, { ...script, kind: "setup", exit: 3 } as const];
    const s = labState({ last: move({ action: "check", ok: false, message: "setup failed", scripts }) });
    expect(failedCheck(s)).toBeNull();
    expect(moveFailure(s)).toBe("Setup failed. The setup script exited with 3.");
  });
  test("of several machines, those that failed are named", () => {
    const vega = { ...script, machine: "vega", output: "not ready" };
    const checks = [{ ...script, exit: 0 }, vega, { ...vega, machine: "polaris", timed_out: true }];
    expect(failedCheck(labState({ last: move({ action: "check", ok: false, scripts: checks }) }))).toEqual({
      key: "check:1", output: "vega:\nnot ready\npolaris:\nnot ready", timedOut: true,
    });
    const setup = { ...vega, kind: "setup", exit: 3 } as const;
    expect(moveFailure(labState({ last: move({ ok: false, message: "", scripts: [setup] }) }))).toBe("The setup script on vega exited with 3.");
  });
  test("nothing is reported while the next move runs", () => {
    const s = labState({ busy: "check", last: move({ action: "check", ok: false, scripts: [script] }) });
    expect(failedCheck(s)).toBeNull();
    expect(moveFailure(s)).toBe("");
  });
});
