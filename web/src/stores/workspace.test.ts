import { expect, test } from "bun:test";
import { ApiError } from "@/api/client";
import type { FilesApi } from "@/api/files";
import { createWorkspace } from "./workspace";

function machine(files: Record<string, string>) {
  const api: FilesApi = {
    async list() {
      return { entries: Object.keys(files).map((name) => ({ name, dir: false })), truncated: false };
    },
    async read(path) {
      const text = files[path];
      if (text === undefined) throw new ApiError(404, "it is not there");
      return { text, version: text, writable: true };
    },
    async write(path, text, version) {
      if (files[path] !== version) throw new ApiError(409, "it changed on the machine");
      return (files[path] = text);
    },
  };
  return createWorkspace(api);
}

test("opening another file saves the first", async () => {
  const files = { a: "1", b: "2" };
  const w = machine(files);
  await w.open("a");
  w.edit(() => "1!");
  expect(await w.open("b")).toBe(true);
  expect(files.a).toBe("1!");
  expect(w.file.value?.text).toBe("2");
});

test("a file with unsaved changes stays open when they cannot be saved", async () => {
  const files = { a: "1", b: "2" };
  const w = machine(files);
  await w.open("a");
  w.edit(() => "mine");
  files.a = "theirs";
  expect(await w.open("b")).toBe(false);
  expect([w.file.value?.path, w.save.value.state]).toEqual(["a", "conflict"]);
  await w.keepMine();
  expect([files.a, w.save.value.state]).toEqual(["mine", "saved"]);
});

test("a conflict can also be settled for the machine's version", async () => {
  const files = { a: "1" };
  const w = machine(files);
  await w.open("a");
  w.edit(() => "mine");
  files.a = "theirs";
  await w.flush();
  await w.useTheirs();
  expect([files.a, w.file.value?.text, w.save.value.state]).toEqual(["theirs", "theirs", "saved"]);
});

test("a refresh shows new files and new text, but never over unsaved work", async () => {
  const files: Record<string, string> = { a: "1" };
  const w = machine(files);
  await w.refresh();
  await w.open("a");
  files["a"] = "2";
  files["new"] = "";
  await w.refresh();
  expect(w.file.value?.text).toBe("2");
  expect(w.folders.get("")?.entries?.map((e) => e.name)).toEqual(["a", "new"]);
  w.edit(() => "mine");
  files["a"] = "3";
  await w.refresh();
  expect(w.file.value?.text).toBe("2");
});

test("a file that cannot be opened says why", async () => {
  const w = machine({});
  await w.open("gone");
  expect(w.problem.value).toBe("gone cannot be opened: it is not there.");
  expect(w.file.value).toBeNull();
});
