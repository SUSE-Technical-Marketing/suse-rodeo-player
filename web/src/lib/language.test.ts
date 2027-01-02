import { expect, test } from "bun:test";
import { languageName } from "./language";

test("a language is called by its own name", () => {
  expect(["en", "es", "pt-br", "ja"].map(languageName)).toEqual(["English", "Español", "Português (Brasil)", "日本語"]);
  expect(languageName("zh")).not.toBe(languageName("zh-tw"));
});

test("an unknown language is called by its code", () => {
  expect(languageName("not a code")).toBe("not a code");
});
