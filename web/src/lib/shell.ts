/** What a shell needs of the terminal it is shown in. */
export interface Screen {
  size(): { cols: number; rows: number };
  write(data: Uint8Array, shown: () => void): void;
  /** Whether the program that reads the input asked for pastes to be marked. */
  marksPastes(): boolean;
}

/** "ended": the student left the shell. "lost": it went with the connection. */
export type ShellState = "connecting" | "running" | "ended" | "lost";

const ACK_EVERY = 64 * 1024;
const MAX_MESSAGE = 1024 * 1024;
const PROMPT_WAIT_MS = 3_000;
const NORMAL_CLOSURE = 1000;

/**
 * One shell on the lab host, over a websocket (internal/terminal has the other
 * side). It lasts as long as the connection does.
 */
export class Shell {
  private readonly socket: WebSocket;
  private readonly early: Uint8Array<ArrayBuffer>[] = [];
  private unacked = 0;
  private promptTimer: ReturnType<typeof setTimeout> | undefined;
  private readonly settled = Promise.withResolvers<boolean>();

  /**
   * Resolves once the shell reads input: true at its first prompt, false when
   * it ended before that. Several lines typed any sooner would run at once.
   */
  readonly ready = this.settled.promise;

  constructor(
    url: string,
    private readonly screen: Screen,
    onState: (state: ShellState) => void,
  ) {
    const { cols, rows } = screen.size();
    this.socket = new WebSocket(`${url}${url.includes("?") ? "&" : "?"}cols=${cols}&rows=${rows}`);
    this.socket.binaryType = "arraybuffer";
    this.socket.onopen = () => {
      onState("running");
      this.resize(); // it may have changed since
      for (const bytes of this.early.splice(0)) this.send(bytes);
    };
    this.socket.onmessage = (event: MessageEvent<ArrayBuffer>) => this.receive(new Uint8Array(event.data));
    this.socket.onclose = (event) => {
      this.finish(false);
      onState(event.code === NORMAL_CLOSURE ? "ended" : "lost");
    };
  }

  type(data: string | Uint8Array<ArrayBuffer>): void {
    const bytes = typeof data === "string" ? new TextEncoder().encode(data) : data;
    if (this.socket.readyState === WebSocket.CONNECTING) this.early.push(bytes);
    else if (this.socket.readyState === WebSocket.OPEN) this.send(bytes);
  }

  private send(bytes: Uint8Array<ArrayBuffer>): void {
    for (let at = 0; at < bytes.length; at += MAX_MESSAGE) this.socket.send(bytes.subarray(at, at + MAX_MESSAGE));
  }

  resize(): void {
    this.tell(this.screen.size());
  }

  /** End it, without a word to onState. */
  close(): void {
    this.socket.onopen = this.socket.onmessage = this.socket.onclose = null;
    this.socket.close();
    this.finish(false);
  }

  private receive(data: Uint8Array): void {
    this.screen.write(data, () => {
      this.unacked += data.length;
      if (this.unacked >= ACK_EVERY) {
        this.tell({ ack: this.unacked });
        this.unacked = 0;
      }
      // Marking pastes comes with the prompt. A student may have turned it off.
      if (this.screen.marksPastes()) this.finish(true);
      else this.promptTimer ??= setTimeout(() => this.finish(true), PROMPT_WAIT_MS);
    });
  }

  private finish(ready: boolean): void {
    clearTimeout(this.promptTimer);
    this.settled.resolve(ready);
  }

  private tell(message: object): void {
    if (this.socket.readyState === WebSocket.OPEN) this.socket.send(JSON.stringify(message));
  }
}
