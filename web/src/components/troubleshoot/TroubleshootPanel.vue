<script setup lang="ts">
// Why a script fails: what the scripts said, and a root shell on every machine.
import { computed, nextTick, onBeforeUnmount, ref, shallowReactive, shallowRef, useTemplateRef, watch } from "vue";
import { api } from "@/api/client";
import type { LabTab, ScriptLog, Troubleshooting } from "@/api/types";
import TerminalPane from "@/components/terminal/TerminalPane.vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { logName } from "@/lib/chapters";
import { useLab } from "@/stores/lab";
import { useTroubleshoot } from "@/stores/troubleshoot";

const POLL_MS = 1_500;

const lab = useLab();
const panel = useTroubleshoot();
const all = shallowRef<Troubleshooting>({ terminals: [], logs: [] });
/** A log's id or a terminal's address; "" until there is something to choose. */
const chosen = ref("");
const log = shallowRef<ScriptLog | null>(null);
const problem = ref(false);
/** Shells started so far. They go on while another thing is shown. */
const shells = shallowReactive<LabTab[]>([]);
const text = useTemplateRef<HTMLElement>("text");
const close = useTemplateRef<HTMLButtonElement>("close");

const isLog = computed(() => all.value.logs.some((l) => l.id === chosen.value));
const status = (l: ScriptLog) => (l.running ? "running" : l.ok ? "passed" : "failed");

async function look(): Promise<void> {
  try {
    all.value = await lab.track(api.troubleshooting());
    chosen.value ||= (all.value.logs.find((l) => !l.ok && !l.running) ?? all.value.logs[0])?.id ?? "";
    await read();
    problem.value = false;
  } catch {
    problem.value = true;
  }
}

/** Fetch the chosen log, unless the one shown is all there is. */
async function read(): Promise<void> {
  const now = all.value.logs.find((l) => l.id === chosen.value);
  const shown = log.value;
  if (!now || (shown?.id === now.id && shown.started === now.started && !shown.running)) return;
  const next = await lab.track(api.scriptLog(now.id));
  if (chosen.value !== now.id) return; // another was chosen meanwhile
  const el = text.value;
  const follow = !el || shown?.id !== next.id || el.scrollTop + el.clientHeight >= el.scrollHeight - 20;
  log.value = next;
  await nextTick();
  if (follow && text.value) text.value.scrollTop = text.value.scrollHeight;
}

function choose(id: string, terminal?: LabTab): void {
  chosen.value = id;
  if (terminal && !shells.some((s) => s.url === terminal.url)) shells.push(terminal);
  if (!terminal) void look();
}

let timer: ReturnType<typeof setTimeout> | undefined;
async function loop(): Promise<void> {
  clearTimeout(timer);
  await look();
  clearTimeout(timer);
  if (panel.open) timer = setTimeout(() => void loop(), POLL_MS);
}
watch(() => panel.open, async (open) => {
  if (!open) return clearTimeout(timer);
  void loop();
  await nextTick();
  close.value?.focus();
}, { immediate: true });
onBeforeUnmount(() => clearTimeout(timer));
</script>

<template>
  <section id="troubleshoot" class="view" aria-labelledby="troubleshootTitle">
    <div class="top">
      <h2 id="troubleshootTitle">Troubleshoot</h2>
      <p>Script logs and root terminals. Both can show passwords of this lab.</p>
      <span class="spacer" />
      <button ref="close" type="button" class="btn outline small" @click="panel.hide">Close</button>
    </div>
    <nav aria-label="Logs and terminals">
      <p class="tag">Root terminals</p>
      <button v-for="t in all.terminals" :key="t.url" type="button" :aria-current="chosen === t.url" @click="choose(t.url, t)">
        <AppIcon name="terminal" /><span>{{ t.title }}</span>
      </button>
      <p class="tag">Script logs</p>
      <button v-for="l in all.logs" :key="l.id" type="button" :aria-current="chosen === l.id" @click="choose(l.id)">
        <span v-if="l.running" class="spin" /><AppIcon v-else :name="l.ok ? 'check' : 'alert'" :class="{ bad: !l.ok }" />
        <span>{{ logName(l) }}</span><span class="how">{{ status(l) }}</span>
      </button>
      <p v-if="!all.logs.length" class="none">No script ran since the player started.</p>
    </nav>
    <div class="what">
      <TerminalPane v-for="s in shells" v-show="chosen === s.url" :key="s.url" :tab="s" />
      <div v-if="isLog && log" class="log">
        <p class="about">{{ logName(log) }}: {{ status(log) }}, {{ log.seconds }} s</p>
        <pre ref="text" tabindex="0" :aria-label="`Log: ${logName(log)}`">{{ log.output || "Nothing yet." }}</pre>
      </div>
      <p v-if="problem" class="problem" role="alert">The lab does not answer. Trying again.</p>
    </div>
  </section>
</template>

<style scoped>
#troubleshoot { z-index: 5; background: var(--page); display: grid; grid-template: auto minmax(0, 1fr) / 290px minmax(0, 1fr);
  overflow: hidden; }
.top { grid-column: 1 / -1; display: flex; align-items: center; gap: 16px; padding: 12px 20px; background: var(--surface);
  border-bottom: 1px solid var(--line); }
.top h2 { margin: 0; font-size: 18px; }
.top p { margin: 0; font-size: 13.5px; color: var(--ink-2); }
nav { overflow: auto; padding: 10px; border-right: 1px solid var(--line); background: var(--surface); }
nav .tag { margin: 12px 8px 6px; }
nav button { display: flex; align-items: center; gap: 10px; width: 100%; padding: 9px 10px; border: 0; border-radius: var(--r-sm);
  background: transparent; color: var(--ink); font-size: 14px; text-align: left; cursor: pointer; }
nav button:hover { background: var(--sunk); }
nav button[aria-current="true"] { background: var(--go-soft); }
nav .how { margin-left: auto; font-size: 12px; color: var(--ink-2); }
nav .bad { color: var(--warn); }
nav .none { margin: 0 8px; font-size: 13.5px; color: var(--ink-2); }
.what { position: relative; min-width: 0; min-height: 0; }
.log { position: absolute; inset: 0; display: flex; flex-direction: column; }
.about { margin: 0; padding: 10px 16px; font-size: 13.5px; color: var(--ink-2); border-bottom: 1px solid var(--line); }
.log pre { flex: 1; min-height: 0; margin: 0; padding: 14px 16px; overflow: auto; font: 13px/1.5 var(--mono);
  white-space: pre-wrap; overflow-wrap: anywhere; background: var(--surface); }
.problem { position: absolute; inset: auto 0 0; margin: 0; padding: 8px 16px; background: var(--warn-soft); color: var(--warn); }
</style>
