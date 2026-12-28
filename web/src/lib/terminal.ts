/** The part of xterm.js that ttyd leaves on its window. */
export interface Terminal {
  paste(text: string): void;
  focus(): void;
  buffer?: { active: { cursorX: number; cursorY: number } };
}

export function terminalIn(frame: HTMLIFrameElement | undefined): Terminal | undefined {
  return (frame?.contentWindow as (Window & { term?: Terminal }) | null | undefined)?.term;
}

const started = new WeakSet<Terminal>();

/**
 * Whether the shell has printed something. ttyd shows its terminal before it
 * is connected and drops what is typed until then. Once started it stays so:
 * a program may well put the cursor back in the corner.
 */
export function hasStarted(term: Terminal): boolean {
  const cursor = term.buffer?.active;
  if (!cursor || cursor.cursorX > 0 || cursor.cursorY > 0) started.add(term);
  return started.has(term);
}
