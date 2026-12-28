<script setup lang="ts">
// A terminal tab: a shell on the lab host. Leaving the page ends it.
import { onBeforeUnmount, onMounted, ref, useTemplateRef } from "vue";
import { Shell, type ShellState } from "@/lib/shell";
import type { TerminalView } from "@/lib/xterm";
import { useTabs, type OpenTab } from "@/stores/tabs";

const props = defineProps<{ tab: OpenTab }>();
const tabs = useTabs();
const host = useTemplateRef<HTMLElement>("host");
const state = ref<ShellState>("connecting");
const failed = ref(false);

let view: TerminalView | undefined;
let shell: Shell | undefined;
let gone = false;

const over = () => state.value === "ended" || state.value === "lost";

/** A new shell; the one there was ends. */
function start(): void {
  if (!view) return;
  shell?.close();
  view.clear();
  state.value = "connecting";
  shell = new Shell(props.tab.url, view, (s) => (state.value = s));
}

function restart(): void {
  start();
  view?.focus();
}

function onInput(data: string | Uint8Array<ArrayBuffer>): void {
  if (!over()) shell?.type(data);
  else if (data === "\r") start();
}

async function open(): Promise<void> {
  try {
    const { openTerminal } = await import("@/lib/xterm");
    if (gone) return;
    view = openTerminal(host.value!, { onInput, onResize: () => shell?.resize() });
    start();
  } catch (error) {
    failed.value = true;
    throw error;
  }
}

/** Type text at the prompt, without pressing Enter. False when there is no shell to take it. */
async function paste(text: string): Promise<boolean> {
  await opened;
  if (over()) start();
  // A reload in the meantime means waiting for the next shell.
  for (let asked; asked !== shell; ) {
    asked = shell;
    if (!(await asked?.ready) && asked === shell) return false;
  }
  if (!view) return false;
  view.paste(text);
  view.focus();
  return true;
}

let opened: Promise<void> = Promise.resolve();
onMounted(() => {
  opened = open().catch((error: unknown) => console.error("no terminal", error));
  tabs.registerTerminal(props.tab.url, { paste, restart });
});
onBeforeUnmount(() => {
  gone = true;
  tabs.registerTerminal(props.tab.url, null);
  shell?.close();
  view?.dispose();
});
</script>

<template>
  <div class="terminal" role="group" :aria-label="tab.title">
    <div ref="host" class="screen" />
    <p v-if="failed" class="over" role="alert">The terminal did not load. Reload this page.</p>
    <p v-else-if="over()" class="over" role="alert">
      <span>{{ state === "ended" ? "This shell has ended." : "The connection to the terminal was lost, and its shell with it." }}</span>
      <button type="button" class="btn outline small" @click="restart">New shell</button>
    </p>
  </div>
</template>

<style scoped>
.terminal { position: absolute; inset: 0; display: flex; flex-direction: column; background: #061815; }
.screen { flex: 1; min-height: 0; margin: 8px 0 4px 10px; overflow: hidden; font-family: var(--mono); }
.over { margin: 0; display: flex; align-items: center; gap: 12px; padding: 8px 14px; font-size: 13.5px;
  color: var(--ink); background: var(--surface); border-top: 1px solid var(--line); }
</style>
