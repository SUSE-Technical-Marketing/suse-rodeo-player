import { defineStore } from "pinia";
import { ref } from "vue";
import { storage } from "@/lib/storage";

/** All that is about one lab; the rest are the student's preferences. */
const ABOUT_THE_LAB = /^rodeo-(lobby|free-seen|last-fail|(cover|steps?|fails|failstep)-\d+)$/;

/**
 * What this browser remembers about the student's way through the track: ticks,
 * screens seen, attempts. The lab itself keeps the real progress. The key names are older than this page.
 */
export const useProgress = defineStore("progress", () => {
  // Storage is not reactive: reads depend on this, writes (ours or another tab's) bump it.
  const version = ref(0);
  window.addEventListener("storage", () => version.value++);

  function read<T>(get: () => T): T {
    void version.value;
    return get();
  }
  function write(key: string, value: string | null): void {
    storage.set(key, value);
    version.value++;
  }

  const seen = (key: string) => read(() => storage.get(key) !== null);

  function doneSteps(chapter: number): Set<number> {
    return read(() => {
      try {
        const list: unknown = JSON.parse(storage.get(`rodeo-steps-${chapter}`) ?? "[]");
        return new Set(Array.isArray(list) ? list.filter((n) => Number.isInteger(n)) : []);
      } catch {
        return new Set();
      }
    });
  }
  function setStepDone(chapter: number, step: number, done: boolean): void {
    const steps = doneSteps(chapter);
    if (done) steps.add(step);
    else steps.delete(step);
    write(`rodeo-steps-${chapter}`, JSON.stringify([...steps]));
  }

  /** Count a failed check once, however often the page sees its result. */
  function recordFailure(chapter: number, step: number, key: string): boolean {
    if (storage.get("rodeo-last-fail") === key) return false;
    write("rodeo-last-fail", key);
    write(`rodeo-fails-${chapter}`, String(attempts(chapter) + 1));
    write(`rodeo-failstep-${chapter}`, String(step));
    return true;
  }
  function clearFailures(chapter: number): void {
    write(`rodeo-fails-${chapter}`, null);
    write(`rodeo-failstep-${chapter}`, null);
  }
  const attempts = (chapter: number) => read(() => storage.integer(`rodeo-fails-${chapter}`) ?? 0);

  /** Forgets all of it when it is about another lab, and says so. */
  function startedOver(lab: string): boolean {
    if (storage.get("rodeo-lab") === lab) return false;
    storage.clear(ABOUT_THE_LAB);
    write("rodeo-lab", lab);
    return true;
  }

  return {
    startedOver,
    lobbySeen: () => seen("rodeo-lobby"),
    markLobbySeen: () => write("rodeo-lobby", "1"),
    coverSeen: (chapter: number) => seen(`rodeo-cover-${chapter}`),
    markCoverSeen: (chapter: number) => write(`rodeo-cover-${chapter}`, "1"),
    openLabSeen: () => seen("rodeo-free-seen"),
    markOpenLabSeen: () => write("rodeo-free-seen", "1"),
    lastStep: (chapter: number) => read(() => storage.integer(`rodeo-step-${chapter}`)),
    setLastStep: (chapter: number, step: number) => write(`rodeo-step-${chapter}`, String(step)),
    doneSteps,
    setStepDone,
    attempts,
    /** The step the student was on when the check failed. */
    failedStep: (chapter: number) => read(() => storage.integer(`rodeo-failstep-${chapter}`)),
    recordFailure,
    clearFailures,
  };
});
