import { expect, test } from "bun:test";
import type { LabTab } from "@/api/types";
import { tabToShow } from "./tabs";

const tab = (title: string, url: string) => ({ title, url, type: "service" }) as LabTab;
const terminal = tab("Terminal", "/t");
const product = tab("Product", "https://p/");
const missing = tab("Missing", "");

test("the open tab stays open, wherever the next chapter lists it", () => {
  expect(tabToShow([terminal, product], product)).toBe(1);
  expect(tabToShow([product, terminal], product)).toBe(0);
  expect(tabToShow([terminal, tab("Same product, other name", "https://p/")], product)).toBe(1);
});

test("a chapter without the open tab starts at its first", () => {
  expect(tabToShow([terminal, tab("Other", "https://o/")], product)).toBe(0);
  expect(tabToShow([], product)).toBe(0);
  expect(tabToShow([terminal], undefined)).toBe(0);
});

test("tabs that are not set up are told apart by their title", () => {
  expect(tabToShow([terminal, tab("Also missing", ""), missing], missing)).toBe(2);
  expect(tabToShow([terminal, tab("Also missing", "")], missing)).toBe(0);
});
