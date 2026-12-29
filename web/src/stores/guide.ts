import { defineStore } from "pinia";
import { computed, ref, shallowRef } from "vue";
import { api } from "@/api/client";
import type { ChapterView } from "@/api/types";
import { failedCheck } from "@/lib/chapters";
import { excerpt, renderChapter } from "@/lib/content";
import { firstOpenStep } from "@/lib/steps";
import { useLab } from "./lab";
import { useProgress } from "./progress";

/** The chapter on screen and the student's place in it. */
export const useGuide = defineStore("guide", () => {
  const lab = useLab();
  const progress = useProgress();

  const chapter = shallowRef<ChapterView | null>(null);
  const rendered = computed(() => (chapter.value ? renderChapter(chapter.value) : null));
  /** The step the student is on. */
  const step = ref(0);
  /** Whether that step's card is open; the student can close it. */
  const stepOpen = ref(true);

  const readingCurrent = computed(() => !!chapter.value && chapter.value.index === lab.state?.current);
  const passed = computed(() => !!chapter.value && !!lab.state?.completed.includes(chapter.value.index));

  let wanted = 0;
  async function load(index: number): Promise<void> {
    const ticket = ++wanted;
    const view = await lab.track(api.chapter(index));
    if (ticket !== wanted) return; // another chapter was picked meanwhile
    chapter.value = view;
    const saved = progress.lastStep(index);
    step.value = saved !== null && saved < view.steps.length && !isDone(saved) ? saved : firstOpenStep(view.steps, isDone);
    stepOpen.value = true;
  }

  /** The same chapter again, where the student is: scripts can have set variables that its text shows. */
  async function reread(): Promise<void> {
    const shown = chapter.value;
    if (!shown) return;
    const ticket = wanted;
    const view = await lab.track(api.chapter(shown.index));
    if (ticket === wanted && JSON.stringify(view) !== JSON.stringify(shown)) chapter.value = view;
  }

  function isDone(index: number): boolean {
    return !!chapter.value && (passed.value || progress.doneSteps(chapter.value.index).has(index));
  }

  function openStep(index: number): void {
    if (!chapter.value) return;
    step.value = index;
    stepOpen.value = true;
    progress.setLastStep(chapter.value.index, index);
  }
  function toggleStep(index: number): void {
    if (index === step.value && stepOpen.value) stepOpen.value = false;
    else openStep(index);
  }
  function toggleDone(index: number): void {
    if (!chapter.value) return;
    const done = !isDone(index);
    progress.setStepDone(chapter.value.index, index, done);
    if (done && index === step.value) openStep(firstOpenStep(chapter.value.steps, isDone));
  }

  /** The failed check to explain, on the step it was run from. Derived, so it survives any reload. */
  const failure = computed(() => {
    const check = lab.state && failedCheck(lab.state);
    if (!check || !chapter.value || !readingCurrent.value) return null;
    const index = chapter.value.index;
    return { ...check, step: progress.failedStep(index) ?? step.value, attempt: Math.max(1, progress.attempts(index)) };
  });

  const stepExcerpt = computed(() => {
    const sections = chapter.value?.steps[step.value]?.sections ?? [];
    return excerpt(sections.map((i) => rendered.value?.html[i] ?? "").join(""));
  });

  return {
    chapter, rendered, step, stepOpen, readingCurrent, passed, failure, stepExcerpt,
    load, reread, isDone, openStep, toggleStep, toggleDone,
  };
});
