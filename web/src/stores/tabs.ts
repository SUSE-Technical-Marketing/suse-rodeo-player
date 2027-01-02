import { defineStore } from "pinia";
import { computed, nextTick, ref, shallowReactive, watch } from "vue";
import type { LabTab } from "@/api/types";
import { tabToShow } from "@/lib/tabs";
import { useEditors } from "./editors";
import { useGuide } from "./guide";
import { useLab } from "./lab";

export type OpenTab = Pick<LabTab, "type" | "url" | "title" | "new_window">;

export interface TerminalHandle {
  paste(text: string): Promise<boolean>;
  restart(): void;
}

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
  const terminals = new Map<string, TerminalHandle>();

  watch(tabs, (list, before) => (activeIndex.value = tabToShow(list, before[activeIndex.value])));
  /** The terminal the student used last. */
  let lastTerminal = "";
  watch(active, (tab) => {
    if (tab?.type === "terminal") lastTerminal = tab.url;
    if (!tab?.url) return;
    const known = opened.findIndex((o) => o.url === tab.url);
    const now = { url: tab.url, title: tab.title, type: tab.type, new_window: tab.new_window };
    if (known < 0) opened.push(now);
    else if (opened[known]!.title !== tab.title) opened[known] = now; // another chapter or language
  }, { immediate: true });

  function show(index: number): void {
    if (tabs.value[index]) activeIndex.value = index;
  }

  /** What a click does: a page that needs a browser tab of its own gets it at once. */
  function open(index: number): void {
    show(index);
    const tab = tabs.value[index];
    if (tab?.new_window && tab.url) window.open(tab.url, "_blank", "noopener");
  }

  const keep = <T>(all: Map<string, T>) => (url: string, it: T | null): void => {
    if (it) all.set(url, it);
    else all.delete(url);
  };

  function reload(): void {
    const tab = active.value;
    if (!tab?.url) return;
    if (tab.type === "code") return void editors.workspace(tab.url).refresh();
    if (tab.type === "terminal") return terminals.get(tab.url)?.restart();
    const frame = frames.get(tab.url);
    if (frame) frame.src = tab.url;
  }

  /**
   * Type text at a terminal's prompt, without pressing Enter. The text does not
   * say which machine it is for, so it goes to the terminal the student used
   * last. False when there is no terminal to reach.
   */
  async function pasteToTerminal(text: string): Promise<boolean> {
    const terminalTabs = tabs.value.filter((t) => t.type === "terminal" && t.url);
    const tab = terminalTabs.find((t) => t.url === lastTerminal) ?? terminalTabs[0];
    if (!tab) return false;
    show(tabs.value.indexOf(tab));
    await nextTick(); // it may be the first time it is shown, and a hidden tab cannot take the focus
    return (await terminals.get(tab.url)?.paste(text.replace(/\n+$/, ""))) ?? false;
  }

  return { tabs, active, activeIndex, opened, show, open, registerFrame: keep(frames), registerTerminal: keep(terminals), reload, pasteToTerminal };
});
