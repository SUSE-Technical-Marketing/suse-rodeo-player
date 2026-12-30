import { afterEach, beforeEach, expect, jest, test } from "bun:test";
import { Shell, type ShellState } from "./shell";

class FakeSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static last: FakeSocket;
  readyState = 0;
  sent: (string | Uint8Array)[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: ArrayBuffer }) => void) | null = null;
  onclose: ((e: { code: number }) => void) | null = null;
  constructor(readonly url: string) {
    FakeSocket.last = this;
  }
  send(data: string | Uint8Array) {
    this.sent.push(data);
  }
  close() {
    this.onclose?.({ code: 1005 });
  }
  open() {
    this.readyState = 1;
    this.onopen?.();
  }
  output(bytes: number) {
    this.onmessage?.({ data: new ArrayBuffer(bytes) });
  }
}

const real = globalThis.WebSocket;
let marks = false;
let states: ShellState[] = [];

beforeEach(() => {
  jest.useFakeTimers();
  globalThis.WebSocket = FakeSocket as unknown as typeof WebSocket;
  marks = false;
  states = [];
});
afterEach(() => {
  jest.useRealTimers();
  globalThis.WebSocket = real;
});

function start(): { shell: Shell; socket: FakeSocket } {
  const screen = { size: () => ({ cols: 90, rows: 20 }), write: (_: Uint8Array, shown: () => void) => shown(), marksPastes: () => marks };
  return { shell: new Shell("/terminal", screen, (s) => states.push(s)), socket: FakeSocket.last };
}
const settled = (shell: Shell) => Promise.race([shell.ready, Promise.resolve().then(() => "waiting")]);

test("it starts at the terminal's size and says so again once connected", () => {
  const { socket } = start();
  expect(socket.url).toBe("/terminal?cols=90&rows=20");
  socket.open();
  expect(socket.sent).toEqual(['{"cols":90,"rows":20}']);
});

test("it is ready at the first prompt, not at the first output", async () => {
  const { shell, socket } = start();
  socket.open();
  socket.output(10);
  expect(await settled(shell)).toBe("waiting");
  marks = true;
  socket.output(10);
  expect(await shell.ready).toBe(true);
});

test("a shell that never marks pastes is ready after a while", async () => {
  const { shell, socket } = start();
  socket.open();
  socket.output(10);
  jest.advanceTimersByTime(3_000);
  expect(await shell.ready).toBe(true);
});

test("shown output is acknowledged, but not in crumbs", () => {
  const { socket } = start();
  socket.open();
  socket.output(60_000);
  expect(socket.sent).toHaveLength(1);
  socket.output(60_000);
  expect(socket.sent.at(-1)).toBe('{"ack":120000}');
});

test("an exit differs from a lost connection", async () => {
  const { shell, socket } = start();
  socket.open();
  socket.onclose?.({ code: 1000 });
  expect(await shell.ready).toBe(false);
  start().socket.onclose?.({ code: 1006 });
  expect(states).toEqual(["running", "ended", "lost"]);
});

test("closing it is not news", async () => {
  const { shell, socket } = start();
  socket.open();
  shell.close();
  expect(await shell.ready).toBe(false);
  expect(states).toEqual(["running"]);
});

test("a very large paste goes in parts", () => {
  const { shell, socket } = start();
  socket.open();
  shell.type("é".repeat(1024 * 1024));
  expect(socket.sent.slice(1).map((m) => m.length)).toEqual([1024 * 1024, 1024 * 1024]);
});

test("what is typed while it connects arrives, and in order", () => {
  const { shell, socket } = start();
  shell.type("ls");
  shell.type("\r");
  expect(socket.sent).toEqual([]);
  socket.open();
  shell.type("x");
  expect(socket.sent.slice(1).map((b) => new TextDecoder().decode(b as Uint8Array))).toEqual(["ls", "\r", "x"]);
});
