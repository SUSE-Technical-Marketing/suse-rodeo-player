import { expect, test } from "bun:test";
import { language } from "@codemirror/language";
import { editorState } from "./codemirror";

const open = (path: string, text = "") => editorState({ path, text, writable: true, onEdit() {}, onSave() {} });

test("line ends survive an edit", () => {
  for (const [text, after] of [["a\r\nb\r\n", "xa\r\nb\r\n"], ["a\nb", "xa\nb"], ["", "x"]] as const) {
    const state = open("f", text);
    expect(state.sliceDoc()).toBe(text);
    expect(state.update({ changes: { from: 0, insert: "x" } }).state.sliceDoc()).toBe(after);
  }
});

test("the language follows the name, else the first line", () => {
  // The older, line-based modes have no name.
  const name = (path: string, text = "") => open(path, text).facet(language)?.name;
  expect(name("a/deploy.yaml")).toBe("yaml");
  expect(name("Dockerfile.dev")).toBe("");
  expect(name("run", "#!/usr/bin/env bash\n")).toBe("shell");
  expect(name("tool", "#!/usr/bin/python3\n")).toBe("python");
  expect(name("notes")).toBeUndefined();
});
