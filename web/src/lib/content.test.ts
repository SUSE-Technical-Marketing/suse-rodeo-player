import { expect, test } from "bun:test";
import { restoreVariables } from "./content";

test("variables in a code block become elements again, still escaped", () => {
  const fenced = "&lt;code class=&quot;rodeo-var&quot; title=&quot;Click to copy&quot;&gt;a&amp;amp;b&amp;lt;i&amp;gt;&lt;/code&gt;";
  expect(restoreVariables(fenced)).toBe('<code class="rodeo-var" title="Click to copy">a&amp;b&lt;i&gt;</code>');
});

test("other escaped markup stays text", () => {
  expect(restoreVariables("&lt;script&gt;")).toBe("&lt;script&gt;");
});
