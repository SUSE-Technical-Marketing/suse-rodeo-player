import { expect, test } from "bun:test";
import { codeOptions, restoreVariables } from "./content";

test("variables in a code block become elements again, still escaped", () => {
  const fenced = "&lt;code class=&quot;rodeo-var&quot; title=&quot;Click to copy&quot;&gt;a&amp;amp;b&amp;lt;i&amp;gt;&lt;/code&gt;";
  expect(restoreVariables(fenced)).toBe('<code class="rodeo-var" title="Click to copy">a&amp;b&lt;i&gt;</code>');
});

test("other escaped markup stays text", () => {
  expect(restoreVariables("&lt;script&gt;")).toBe("&lt;script&gt;");
});

test("a code block's opening line says how it looks and which buttons it gets", () => {
  const plain = { copy: true, run: false, wrap: false, numbers: false };
  const run = { ...plain, run: true };
  // Only a whole word counts.
  for (const c of ["", "language-bash", "language-txt", "language-runner", "language-bash,prerun", "run"]) expect(codeOptions(c)).toEqual(plain);
  for (const c of ["language-bash,run", "language-run", "hljs language-txt,run"]) expect(codeOptions(c)).toEqual(run);
  expect(codeOptions("language-bash,wrap,run")).toEqual({ ...run, wrap: true });
  expect(codeOptions("language-bash,nocopy")).toEqual({ ...plain, copy: false });
  expect(codeOptions("language-bash,nocopy,run,line-numbers,wrap")).toEqual({ copy: false, run: true, wrap: true, numbers: true });
});
