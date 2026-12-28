// All of xterm.js; loaded with the first terminal tab. Import it from nowhere else.
import { FitAddon } from "@xterm/addon-fit";
import { WebLinksAddon } from "@xterm/addon-web-links";
import { Terminal } from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import { copyText } from "./clipboard";
import type { Screen } from "./shell";

// Dark in both themes: programs choose their colours for a dark terminal.
const COLORS = {
  background: "#061815", foreground: "#e3efea", cursor: "#90ebcd", cursorAccent: "#061815", selectionBackground: "#1d5a47",
  black: "#24493f", red: "#ff8a80", green: "#30ba78", yellow: "#efd37a", blue: "#6fb1ff", magenta: "#c4a5ff", cyan: "#6fd6d6", white: "#c9ddd6",
  brightBlack: "#7f9c93", brightRed: "#ffb0a8", brightGreen: "#90ebcd", brightYellow: "#ffe9a3", brightBlue: "#a8d0ff",
  brightMagenta: "#dcc8ff", brightCyan: "#a5ecec", brightWhite: "#ffffff",
};

export interface TerminalView extends Screen {
  paste(text: string): void;
  focus(): void;
  clear(): void;
  dispose(): void;
}

interface Handlers {
  onInput(data: string | Uint8Array<ArrayBuffer>): void;
  onResize(): void;
}

export function openTerminal(host: HTMLElement, { onInput, onResize }: Handlers): TerminalView {
  const fontFamily = getComputedStyle(host).fontFamily;
  const term = new Terminal({ fontFamily, fontSize: 14, scrollback: 10_000, cursorBlink: true, theme: COLORS });
  const fit = new FitAddon();
  term.loadAddon(fit);
  term.loadAddon(new WebLinksAddon());
  term.open(host);
  fit.fit();

  term.onData(onInput);
  term.onBinary((data) => onInput(Uint8Array.from(data, (c) => c.charCodeAt(0)))); // some mouse reports
  term.onResize(onResize);
  // Ctrl+C is taken, and Ctrl+Shift+C opens the browser's developer tools.
  const copySelection = () => {
    if (term.hasSelection()) void copyText(term.getSelection());
  };
  term.onSelectionChange(copySelection);
  term.attachCustomKeyEventHandler((event) => {
    if (!(event.ctrlKey && event.shiftKey && event.code === "KeyC")) return true;
    event.preventDefault();
    if (event.type === "keydown") copySelection();
    return false;
  });

  const resized = new ResizeObserver(() => {
    if (host.clientWidth && host.clientHeight) fit.fit(); // it has no size while its tab is hidden
  });
  resized.observe(host);

  return {
    size: () => ({ cols: term.cols, rows: term.rows }),
    write: (data, shown) => term.write(data, shown),
    marksPastes: () => term.modes.bracketedPasteMode,
    paste: (text) => term.paste(text),
    focus: () => term.focus(),
    clear: () => term.write("\x1bc"), // in line with what is still to be written, unlike reset()
    dispose() {
      resized.disconnect();
      term.dispose();
    },
  };
}
