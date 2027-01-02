import { defineStore } from "pinia";
import { ref, shallowRef } from "vue";
import { api, ApiError } from "@/api/client";
import type { Action, ChapterView, LabState } from "@/api/types";
import { chapterName, failedCheck, trackDone } from "@/lib/chapters";
import { barrier, nextScreen } from "@/lib/flow";
import { useEditors } from "./editors";
import { useGuide } from "./guide";
import { useLab } from "./lab";
import { usePreferences } from "./preferences";
import { useProgress } from "./progress";

export type Screen =
  | { name: "lobby" }
  | { name: "cover" }
  | { name: "complete"; chapter: ChapterView; wholeTrack: boolean };

export interface Notice {
  title: string;
  detail: string;
}

const BUSY_POLL_MS = 2_000;
/** After the student did something. Most scripts take no time, and then neither should the page. */
const FIRST_POLL_MS = 200;
const IDLE_POLL_MS = 5_000;
const NOTICE_MS = 10_000;

/**
 * Drives the page: follows the lab, starts moves and decides which screen the
 * student sees. Components call this; the other stores only hold state.
 */
export const useSession = defineStore("session", () => {
  const lab = useLab();
  const guide = useGuide();
  const editors = useEditors();
  const progress = useProgress();
  const preferences = usePreferences();

  const screen = shallowRef<Screen | null>(null);
  const notice = shallowRef<Notice | null>(null);
  /** Why a click had no effect. */
  const error = ref("");
  /** The chapter the student asked to skip to, waiting for a yes. */
  const skipTarget = ref<number | null>(null);

  // -- following the lab ----------------------------------------------------

  // This tab started the move, so it follows the lab even from an older chapter.
  let ownMove = false;
  // Scripts ran since the chapter's text was read.
  let staleText = false;
  // What is on screen was read in another language.
  let otherLanguage = false;
  let queue: Promise<void> = Promise.resolve();
  let timer: ReturnType<typeof setTimeout> | undefined;
  let noticeTimer: ReturnType<typeof setTimeout> | undefined;

  /** One at a time and in order, so an old answer never overwrites a newer one. */
  function refresh(): Promise<void> {
    queue = queue.then(sync).catch(() => {}); // lab.connection tells the student
    return queue;
  }

  async function sync(): Promise<void> {
    const prev = lab.state;
    const next = await lab.fetchState();
    if (progress.startedOver(next.lab) && prev) return location.reload(); // all on this page is of the old lab
    lab.accept(next);
    document.title = next.title;

    const moved = !!prev && prev.current !== next.current;
    if (next.chapters.length) {
      const follow = ownMove || guide.chapter?.index === prev?.current;
      if (!guide.chapter || (moved && follow)) await guide.load(next.current);
    } else if (!progress.openLabSeen()) {
      progress.markOpenLabSeen();
      preferences.foldGuide(true);
    }
    // A cover still open from before the move belongs to the old chapter.
    if (moved && screen.value?.name === "cover") screen.value = null;
    if (!next.busy) {
      ownMove = false;
      if (next.last && next.last.finished !== prev?.last?.finished) {
        staleText = !!prev;
        finished(next, !!prev);
      }
    }
    await showNextScreen(prev, next);
    // When one of these fails, it is done again after the next look at the lab.
    if (otherLanguage) await translate();
    if (next.busy || !staleText) return;
    await guide.reread();
    staleText = false;
  }

  /** The texts on screen in the language of now. */
  async function translate(): Promise<void> {
    const { language } = preferences;
    await guide.reread();
    const shown = screen.value;
    if (shown?.name === "complete") {
      const chapter = await lab.fetchChapter(shown.chapter.index);
      if (screen.value === shown) screen.value = { ...shown, chapter };
    }
    if (language === preferences.language) otherLanguage = false;
  }

  function finished(state: LabState, seenHappening: boolean): void {
    const check = failedCheck(state);
    if (check && guide.readingCurrent) {
      if (progress.recordFailure(state.current, guide.step, check.key)) guide.openStep(guide.step);
    } else if (state.last!.ok && state.last!.action === "check") {
      const passed = state.completed.at(-1);
      if (passed !== undefined) progress.clearFailures(passed);
    }
    if (seenHappening && state.last!.ok) announce(state);
  }

  function announce(state: LabState): void {
    const chapter = state.chapters[state.current];
    const n = state.current + 1;
    if (!chapter) return;
    if (state.last!.action === "skip") {
      notice.value = { title: `Skipped to chapter ${n}`, detail: chapterName(chapter) };
    } else if (state.last!.action === "enter") {
      const then = chapter.check ? "press Check my work." : "move on.";
      notice.value = { title: `Chapter ${n} is ready`, detail: `Work through the steps, then ${then}` };
    } else {
      return; // a passed chapter gets its own screen
    }
    clearTimeout(noticeTimer);
    noticeTimer = setTimeout(() => (notice.value = null), NOTICE_MS);
  }

  async function showNextScreen(prev: LabState | null, state: LabState): Promise<void> {
    const next = nextScreen(prev, state, {
      open: screen.value !== null,
      readingCurrent: guide.readingCurrent,
      lobbySeen: progress.lobbySeen(),
      coverSeen: progress.coverSeen(state.current),
    });
    if (next?.name === "complete") {
      const chapter = await lab.fetchChapter(next.chapter);
      const wholeTrack = trackDone(state) && next.chapter === state.chapters.length - 1;
      screen.value = { name: "complete", chapter, wholeTrack };
    } else if (next?.name === "cover") {
      showCover();
    } else if (next) {
      screen.value = next;
    }
  }

  let busyPoll = BUSY_POLL_MS;
  async function loop(): Promise<void> {
    if (!document.hidden || lab.busy) await refresh();
    clearTimeout(timer);
    const soon = lab.busy || lab.connection === "lost";
    timer = setTimeout(() => void loop().then(startSetup), soon ? busyPoll : IDLE_POLL_MS);
    busyPoll = Math.min(2 * busyPoll, BUSY_POLL_MS);
  }

  function start(): void {
    void loop();
    document.addEventListener("visibilitychange", () => {
      if (!document.hidden) void loop();
    });
    window.addEventListener("beforeunload", (e) => {
      if (!editors.dirty()) return;
      void editors.flush();
      e.preventDefault(); // the browser asks before it drops unsaved work
    });
  }

  // -- what the student does ------------------------------------------------

  async function run(action: Action, target?: number): Promise<void> {
    if (!lab.state) return;
    error.value = "";
    notice.value = null;
    busyPoll = FIRST_POLL_MS;
    let problem = "";
    try {
      await editors.flush(); // the check must see what the student just typed
      await lab.track(api.move(action, lab.state.current, target));
      ownMove = true;
    } catch (e) {
      if (e instanceof ApiError && e.status === 409 && action === "enter") problem = ""; // another browser tab was first
      else if (e instanceof ApiError && e.status !== 401) problem = e.message[0]!.toUpperCase() + e.message.slice(1) + ".";
      else if (!(e instanceof ApiError)) problem = "Your lab did not answer. Try again in a moment.";
    }
    // Also after a refusal: it means this page was behind.
    await loop();
    if (problem) {
      error.value = problem;
      preferences.foldGuide(false);
    }
  }

  /** Read a chapter, or ask to skip to one that is still ahead. */
  async function goTo(index: number): Promise<void> {
    if (!lab.state || !lab.state.prepared) return;
    // The header stays reachable above the full screens. It is no way past them.
    if (guide.readingCurrent && index >= lab.state.current && barrier(lab.state, true)) return;
    screen.value = null;
    if (index > lab.state.readable) {
      askSkip(index);
      return;
    }
    skipTarget.value = null;
    error.value = "";
    try {
      await guide.load(index);
      if (barrier(lab.state, guide.readingCurrent)) showCover();
    } catch (e) {
      if (e instanceof ApiError && e.status !== 401) error.value = `Chapter ${index + 1} could not be opened.`;
    }
  }

  /** At any moment: nothing in the lab depends on the language. */
  function setLanguage(code: string): void {
    preferences.setLanguage(code);
    otherLanguage = true;
    void refresh();
  }

  function askSkip(index: number): void {
    if (lab.busy) return;
    skipTarget.value = index;
    preferences.foldGuide(false);
  }
  function answerSkip(yes: boolean): void {
    const target = skipTarget.value;
    skipTarget.value = null;
    if (yes && target !== null) void run("skip", target);
  }

  /** The chapter's setup starts when the student gets here. */
  function showCover(): void {
    screen.value = { name: "cover" };
    startSetup();
  }
  /** Not during another move. So this is also asked after each look at the lab. */
  function startSetup(): void {
    if (screen.value?.name !== "cover" || !guide.readingCurrent || lab.busy) return;
    if (lab.state!.setup === "waiting" && !lab.state!.entered) void run("enter");
  }
  function showCoverOnce(): void {
    if (!guide.readingCurrent) return;
    if (!progress.coverSeen(guide.chapter!.index) || barrier(lab.state!, true)) showCover();
  }
  function leaveLobby(): void {
    progress.markLobbySeen();
    screen.value = null;
    showCoverOnce();
  }
  function leaveCover(): void {
    if (guide.chapter) progress.markCoverSeen(guide.chapter.index);
    screen.value = null;
  }
  function leaveComplete(): void {
    screen.value = null;
    showCoverOnce();
  }

  return {
    screen, notice, error, skipTarget,
    start, run, goTo, setLanguage, askSkip, answerSkip, showCover, leaveLobby, leaveCover, leaveComplete,
  };
});
