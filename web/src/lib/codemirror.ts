// How the code editor is set up. Loaded with the first editor tab, not with the page.
import { indentWithTab } from "@codemirror/commands";
import { HighlightStyle, indentUnit, syntaxHighlighting } from "@codemirror/language";
import { EditorState, type Extension } from "@codemirror/state";
import { EditorView, keymap } from "@codemirror/view";
import { tags as t } from "@lezer/highlight";
import { basicSetup } from "codemirror";
import { languageOf } from "./languages";

/** Colours come from CSS (see CodeEditor.vue), so the page's theme button works here too. */
const theme = EditorView.theme({
  "&": { height: "100%", color: "var(--ink)", backgroundColor: "var(--surface)", fontSize: "13px" },
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": { fontFamily: "var(--mono)", lineHeight: "1.55" },
  ".cm-content": { caretColor: "var(--ink)" },
  ".cm-cursor": { borderLeftColor: "var(--ink)" },
  ".cm-gutters": { backgroundColor: "var(--sunk)", color: "var(--ink-3)", borderRight: "1px solid var(--line)" },
  ".cm-activeLine": { backgroundColor: "var(--ed-line)" },
  ".cm-activeLineGutter": { backgroundColor: "transparent", color: "var(--ink)" },
  "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground": {
    background: "var(--ed-selection)",
  },
  ".cm-panels": { backgroundColor: "var(--sunk)", color: "var(--ink)", borderColor: "var(--line)" },
  ".cm-textfield": { backgroundColor: "var(--surface)", border: "1px solid var(--line-2)" },
  ".cm-button": { background: "var(--surface)", border: "1px solid var(--line-2)" },
  ".cm-tooltip": { backgroundColor: "var(--surface)", border: "1px solid var(--line)" },
  ".cm-foldPlaceholder": { backgroundColor: "var(--sunk)", border: "1px solid var(--line)", color: "var(--ink-2)" },
});

const colours = HighlightStyle.define([
  { tag: [t.keyword, t.modifier, t.operatorKeyword, t.controlKeyword], color: "var(--ed-keyword)" },
  { tag: [t.propertyName, t.attributeName, t.definition(t.propertyName), t.tagName], color: "var(--ed-name)" },
  { tag: [t.string, t.special(t.string), t.regexp], color: "var(--ed-string)" },
  { tag: [t.number, t.bool, t.null, t.atom], color: "var(--ed-value)" },
  { tag: [t.function(t.variableName), t.standard(t.variableName), t.className, t.typeName], color: "var(--ed-function)" },
  { tag: [t.comment, t.meta], color: "var(--ed-comment)" },
  { tag: t.heading, fontWeight: "700", color: "var(--ed-name)" },
  { tag: t.link, color: "var(--link)", textDecoration: "underline" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strong, fontWeight: "700" },
  { tag: t.invalid, color: "var(--warn)" },
]);

export interface EditorOptions {
  path: string;
  text: string;
  writable: boolean;
  onEdit(text: () => string): void;
  onSave(): void;
}

export function editorState({ path, text, writable, onEdit, onSave }: EditorOptions): EditorState {
  const extensions: Extension[] = [
    keymap.of([{ key: "Mod-s", run: () => (onSave(), true) }, indentWithTab]),
    basicSetup,
    indentUnit.of("  "),
    languageOf(path, text),
    syntaxHighlighting(colours),
    theme,
    EditorView.contentAttributes.of({ "aria-label": `Contents of ${path}` }),
    EditorView.updateListener.of((u) => {
      if (u.docChanged) onEdit(() => u.state.sliceDoc()); // sliceDoc keeps the file's line ends
    }),
  ];
  // Files written on Windows keep their line ends; mixed ones become plain on the first edit.
  if (text.includes("\r\n") && !/(^|[^\r])\n/.test(text)) extensions.push(EditorState.lineSeparator.of("\r\n"));
  if (!writable) extensions.push(EditorState.readOnly.of(true));
  return EditorState.create({ doc: text, extensions });
}
