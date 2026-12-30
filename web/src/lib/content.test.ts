import { expect, test } from "bun:test";
import { codeOptions, restoreVariables } from "./content";

test("variables in a code block become elements again, still escaped", () => {
  const fenced = "&lt;code class=&quot;rodeo-var&quot; title=&quot;Click to copy&quot;&gt;a&amp;amp;b&amp;lt;i&amp;gt;&lt;/code&gt;";
  expect(restoreVariables(fenced)).toBe('<code class="rodeo-var" title="Click to copy">a&amp;b&lt;i&gt;</code>');
});

test("other escaped markup stays text", () => {
  expect(restoreVariables("&lt;script&gt;")).toBe("&lt;script&gt;");
});

test("a code block says which buttons it gets", () => {
  const both = { copy: true, run: true }, copyOnly = { copy: true, run: false };
  for (const c of ["language-bash,run", "language-bash,wrap,run", "language-run", "hljs language-txt,run"]) expect(codeOptions(c)).toEqual(both);
  // Only the whole word counts.
  for (const c of ["", "language-bash", "language-txt", "language-runner", "language-bash,prerun", "run"]) expect(codeOptions(c)).toEqual(copyOnly);
  expect(codeOptions("language-bash,nocopy")).toEqual({ copy: false, run: false });
  expect(codeOptions("language-bash,nocopy,run")).toEqual({ copy: false, run: true });
});
