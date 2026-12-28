import { expect, test } from "bun:test";
import { contrastRatio, parseColor, readable } from "./contrast";

test("colours are read with their transparency", () => {
  expect(parseColor("rgb(1, 2, 3)")).toEqual({ rgb: [1, 2, 3], alpha: 1 });
  expect(parseColor("rgba(1, 2, 3, 0.5)")).toEqual({ rgb: [1, 2, 3], alpha: 0.5 });
});

test("only text that is hard to read changes, and then reads", () => {
  expect(readable([0, 0, 0], [255, 255, 255], [12, 50, 44])).toBeNull();
  const better = readable([238, 238, 238], [255, 255, 255], [12, 50, 44])!;
  expect(contrastRatio(better, [255, 255, 255])).toBeGreaterThanOrEqual(4.5);
});
