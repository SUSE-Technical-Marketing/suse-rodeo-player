import { defineStore } from "pinia";
import { computed, nextTick, ref, shallowReactive, watch } from "vue";
import type { LabTab } from "@/api/types";
import { hasStarted, terminalIn } from "@/lib/terminal";
import { useEditors } from "./editors";
import { useGuide } from "./guide";
import { useLab } from "./lab";

export interface OpenTab {
  type: string;
  url: string;
  title: string;
}

const PASTE_TRIES = 20;
const PASTE_WAIT_MS = 300;

/** The lab's tabs: terminal, product UIs and editors. */
export const useTabs = defineStore("tabs", () => {
  const lab = useLab();
  const guide = useGuide();
  const editors = useEditors();

  const tabs = computed<LabTab[]>(() => guide.chapter?.tabs ?? (lab.hasTrack ? [] : (lab.state?.tabs ?? [])));
  const activeIndex = ref(0);
  const active = computed(() => tabs.value[activeIndex.value] ?? null);

  /**
   * Every tab shown so far. Product UIs are heavy, so a tab loads when it is
   * first shown; it then stays in the page, across chapters, or the student
   * would lose the terminal session. Only ever append: moving a frame reloads it.
   */
  const opened = shallowReactive<OpenTab[]>([]);
  const frames = new Map<string, HTMLIFrameElement>();
  /** Frames that still hold the page they are about to leave. */
  const reloading = new WeakSet<HTMLIFrameElement>();

  watch(tabs, (list) => (activeIndex.value = Math.max(0, Math.min(activeIndex.value, list.length - 1))));
  watch(active, (tab) => {
    if (tab?.url && !opened.some((o) => o.url === tab.url)) opened.push({ url: tab.url, title: tab.title, type: tab.type });
  }, { immediate: true });

  function show(index: number): void {
    if (tabs.value[index]) activeIndex.value = index;
  }

  function register(url: string, frame: HTMLIFrameElement | null): void {
    if (frame) frames.set(url, frame);
    else frames.delete(url);
  }

  function reload(): void {
    const url = active.value?.url;
    if (url && active.value?.type === "code") return void editors.workspace(url).refresh();
    const frame = url && frames.get(url);
    if (!frame) return;
    reloading.add(frame);
    frame.addEventListener("load", () => reloading.delete(frame), { once: true });
    frame.src = url;
  }

  /**
   * Type text at the terminal's prompt, without pressing Enter. The terminal
   * (ttyd) is on this origin, so its xterm can take a paste. False when there
   * is no terminal to reach.
   */
  async function pasteToTerminal(text: string): Promise<boolean> {
    const tab = tabs.value.find((t) => t.type === "terminal" && t.url);
    if (!tab) return false;
    show(tabs.value.indexOf(tab));
    await nextTick(); // a hidden frame cannot take the focus
    for (let i = 0; i <= PASTE_TRIES; i++) {
      const frame = frames.get(tab.url);
      try {
        const term = frame && !reloading.has(frame) ? terminalIn(frame) : undefined;
        if (term && (hasStarted(term) || i === PASTE_TRIES)) {
          term.paste(text.replace(/\n+$/, ""));
          frame!.focus();
          term.focus();
          return true;
        }
      } catch {
        return false; // on another origin
      }
      await new Promise((r) => setTimeout(r, PASTE_WAIT_MS)); // it may still be loading
    }
    return false;
  }

  return { tabs, active, activeIndex, opened, show, register, reload, pasteToTerminal };
});
