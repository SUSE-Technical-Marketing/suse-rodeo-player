// Track Markdown to HTML the page can insert. Pure: text in, text out.
import DOMPurify from "dompurify";
import { marked } from "marked";
import type { ChapterView } from "@/api/types";
import { iconSvg } from "./icons";

export interface Rendered {
  html: string;
  /** The track's own <style> blocks; they apply to the whole chapter. */
  css: string;
}

/**
 * A variable inside a fenced code block comes back from marked escaped, so
 * turn the server's two exact markups (runner.render_body) back into elements.
 * Their values are escaped twice, by the server and by marked: undo one.
 */
export function restoreVariables(html: string): string {
  const once = (s: string) => s.replace(/&amp;/g, "&");
  return html
    .replace(
      /&lt;code class=&quot;rodeo-var&quot; title=&quot;Click to copy&quot;&gt;([\s\S]*?)&lt;\/code&gt;/g,
      (_, v: string) => `<code class="rodeo-var" title="Click to copy">${once(v)}</code>`,
    )
    .replace(
      /&lt;span class=&quot;rodeo-var-missing&quot;&gt;([\s\S]*?)&lt;\/span&gt;/g,
      (_, v: string) => `<span class="rodeo-var-missing">${once(v)}</span>`,
    );
}

/**
 * Takes the <style> blocks out of the HTML. Before sanitizing: DOMPurify drops
 * a whole block for a tag in one of its comments. The CSS never goes back
 * into HTML: the page sets it as the text of a style element.
 */
function takeStyles(html: string): { html: string; css: string } {
  const box = document.createElement("template"); // nothing in a template runs or loads
  box.innerHTML = html;
  const styles = [...box.content.querySelectorAll("style")];
  styles.forEach((s) => s.remove());
  return { html: box.innerHTML, css: styles.map((s) => s.textContent).join("\n") };
}

/** Track text may carry tab buttons, but never run code or submit anything. */
function sanitize(html: string): DocumentFragment {
  const clean = DOMPurify.sanitize(html, {
    RETURN_DOM_FRAGMENT: true,
    ADD_ATTR: ["target"],
    FORBID_TAGS: ["style", "form", "input", "textarea", "select"],
  });
  return clean ?? document.createDocumentFragment();
}

/**
 * What a code block's opening line asks for, as in ```bash,wrap,run. marked
 * keeps that line as the class. A block without a language is known too: ```run.
 */
export function codeOptions(className: string): { copy: boolean; run: boolean } {
  const words = /(?:^|\s)language-(\S+)/.exec(className)?.[1]?.split(",") ?? [];
  return { copy: !words.includes("nocopy"), run: words.includes("run") };
}

function addCodeBar(pre: HTMLPreElement): void {
  // The track format's own wrapper (div.my-3, bar first): tracks style it.
  if (pre.parentElement?.classList.contains("my-3")) return;
  const wrap = document.createElement("div");
  wrap.className = "my-3";
  const { copy, run } = codeOptions(pre.querySelector("code")?.className ?? "");
  const copyButton =
    `<button type="button" class="copy" title="Copy to clipboard" aria-label="Copy to clipboard">${iconSvg("copy")}<span class="label">Copy</span></button>`;
  const runButton =
    `<button type="button" class="paste" title="Paste into the terminal tab (it does not press Enter)">${iconSvg("terminal")}<span class="label">Paste in terminal</span></button>`;
  if (copy || run) wrap.innerHTML = `<div class="copybar">${copy ? copyButton : ""}${run ? runButton : ""}</div>`;
  pre.replaceWith(wrap);
  wrap.append(pre);
}

/** GitHub style callouts: a quote that starts with [!NOTE], [!WARNING], ... */
function markCallout(quote: HTMLQuoteElement): void {
  const first = quote.firstElementChild;
  const text = first?.firstChild;
  if (!first || text?.nodeType !== Node.TEXT_NODE) return;
  const match = /^\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*/i.exec(text.textContent ?? "");
  if (!match) return;
  const kind = match[1]!.toLowerCase();
  text.textContent = text.textContent!.slice(match[0].length);
  if (first.firstChild?.nodeName === "BR") first.firstChild.remove();
  const title = document.createElement("span");
  title.className = "callout-title";
  title.textContent = kind[0]!.toUpperCase() + kind.slice(1);
  quote.classList.add("callout", kind);
  quote.prepend(title);
}

export function renderMarkdown(markdown: string): Rendered {
  const { html, css } = takeStyles(restoreVariables(marked.parse(markdown, { async: false }) as string));
  const doc = sanitize(html);
  doc.querySelectorAll("pre").forEach(addCodeBar);
  doc.querySelectorAll("blockquote").forEach(markCallout);
  doc.querySelectorAll("img").forEach((img) => {
    img.loading = "lazy";
    img.decoding = "async";
  });
  // Following a link in place would end the student's terminal session.
  doc.querySelectorAll<HTMLAnchorElement>("a[href]:not([href^='#'])").forEach((a) => {
    a.target = "_blank";
    a.rel = "noopener";
  });
  const box = document.createElement("div");
  box.append(doc);
  return { html: box.innerHTML, css };
}

export interface RenderedChapter {
  /** HTML per section, by the section's index. */
  html: string[];
  css: string;
}

export function renderChapter(chapter: ChapterView): RenderedChapter {
  const parts = chapter.sections.map((s) => renderMarkdown(s.markdown));
  return { html: parts.map((p) => p.html), css: parts.map((p) => p.css).filter(Boolean).join("\n") };
}

/** The first real sentence of a step, for the small card. */
export function excerpt(html: string, max = 180): string {
  const box = document.createElement("template");
  box.innerHTML = html;
  const p = [...box.content.querySelectorAll("p")].find((x) => x.textContent.trim().length > 20);
  const text = p?.textContent.trim().replace(/\s+/g, " ") ?? "";
  return text.length > max ? `${text.slice(0, max - 3).replace(/\s+\S*$/, "")}…` : text;
}
