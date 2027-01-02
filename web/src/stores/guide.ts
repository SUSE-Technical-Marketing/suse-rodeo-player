import { defineStore } from "pinia";
import { computed, ref, shallowRef } from "vue";
import type { ChapterView } from "@/api/types";
import { failedCheck } from "@/lib/chapters";
import { excerpt, renderChapter } from "@/lib/content";
import { firstOpenStep } from "@/lib/steps";
import { useLab } from "./lab";
import { usePreferences } from "./preferences";
import { useProgress } from "./progress";

/** The chapter on screen and the student's place in it. */
export const useGuide = defineStore("guide", () => {
  const lab = useLab();
  const progress = useProgress();
  const preferences = usePreferences();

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
    const { language } = preferences;
    const view = await lab.fetchChapter(index);
    if (ticket !== wanted) return; // another chapter was picked meanwhile
    if (language !== preferences.language) return load(index);
    chapter.value = view;
    const saved = progress.lastStep(index);
    step.value = saved !== null && saved < view.steps.length && !isDone(saved) ? saved : firstOpenStep(view.steps, isDone);
    stepOpen.value = true;
  }

  /** The same chapter again, where the student is: in another language, or with variables that scripts have set. */
  async function reread(): Promise<void> {
    const shown = chapter.value;
    if (!shown) return;
    const { language } = preferences;
    const view = await lab.fetchChapter(shown.index);
    if (chapter.value === shown && language === preferences.language && JSON.stringify(view) !== JSON.stringify(shown)) chapter.value = view;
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
