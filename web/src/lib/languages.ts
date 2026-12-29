import { LanguageSupport, StreamLanguage, type StreamParser } from "@codemirror/language";
import { css } from "@codemirror/lang-css";
import { html } from "@codemirror/lang-html";
import { javascript, tsxLanguage } from "@codemirror/lang-javascript";
import { json } from "@codemirror/lang-json";
import { markdown } from "@codemirror/lang-markdown";
import { python } from "@codemirror/lang-python";
import { xml } from "@codemirror/lang-xml";
import { yaml } from "@codemirror/lang-yaml";
import { dockerFile } from "@codemirror/legacy-modes/mode/dockerfile";
import { go } from "@codemirror/legacy-modes/mode/go";
import { nginx } from "@codemirror/legacy-modes/mode/nginx";
import { properties } from "@codemirror/legacy-modes/mode/properties";
import { shell } from "@codemirror/legacy-modes/mode/shell";
import { toml } from "@codemirror/legacy-modes/mode/toml";
import type { Extension } from "@codemirror/state";

const simple = (parser: StreamParser<unknown>) => () => StreamLanguage.define(parser);

// Closing tags are left to the student: the editor would add the closing tag but does not
// let them type over it, so typing the whole tag would give two.
// javascript() has no option for it; its `jsx` one is what adds it.
const tsx = () => new LanguageSupport(tsxLanguage, javascript({ typescript: true }).support);

const LANGUAGES: [names: RegExp, language: () => Extension][] = [
  [/\.ya?ml$|^(\.?kubeconfig|config\.yaml\..*)$/, yaml],
  [/\.json$/, json],
  [/\.(ba|z|k)?sh$|^\.(bash|zsh)?(rc|_profile|profile|bashrc|zshrc|bash_aliases)$/, simple(shell)],
  [/^(docker|container)file|\.dockerfile$/, simple(dockerFile)],
  [/\.py$/, python],
  [/\.[cm]?[jt]sx?$/, tsx],
  [/\.(html?|vue)$/, () => html({ autoCloseTags: false })],
  [/\.css$/, css],
  [/\.(md|markdown)$/, markdown],
  [/\.(xml|svg)$/, () => xml({ autoCloseTags: false })],
  [/\.go$/, simple(go)],
  [/\.toml$/, simple(toml)],
  [/^nginx.*\.conf$/, simple(nginx)],
  [/\.(ini|conf|cfg|cnf|env|properties|service|socket|timer|mount|network|repo)$|^\.env/, simple(properties)],
];

/** Highlighting for a file, by its name or else its first line; none when unknown. */
export function languageOf(path: string, text: string): Extension {
  const name = path.slice(path.lastIndexOf("/") + 1).toLowerCase();
  const known = LANGUAGES.find(([names]) => names.test(name));
  if (known) return known[1]();
  if (/^#!.*\b(ba|z|k)?sh\b/.test(text)) return simple(shell)();
  if (/^#!.*\bpython/.test(text)) return python();
  return [];
}
