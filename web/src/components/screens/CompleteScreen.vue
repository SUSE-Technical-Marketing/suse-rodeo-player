<script setup lang="ts">
// After a pass: what was done, what comes next and why it matters.
import { computed, onMounted, useTemplateRef } from "vue";
import type { ChapterView } from "@/api/types";
import AppIcon from "@/components/ui/AppIcon.vue";
import TrackContent from "@/components/ui/TrackContent.vue";
import TrackStyles from "@/components/ui/TrackStyles.vue";
import { chapterName, trackDone } from "@/lib/chapters";
import { renderChapter } from "@/lib/content";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const props = defineProps<{ chapter: ChapterView; wholeTrack: boolean }>();
const lab = useLab();
const session = useSession();
const go = useTemplateRef<HTMLButtonElement>("go");

/** The whole track lists its chapters, one chapter lists its tasks. */
const done = computed(() => {
  if (props.wholeTrack) {
    // A chapter the student skipped was solved for them: say so, not a tick.
    return lab.state!.chapters.map((c) => ({ text: `${c.index + 1} · ${chapterName(c)}`, skipped: lab.state!.skipped.includes(c.index) }));
  }
  const tasks = props.chapter.steps.filter((s) => s.kind === "task" && s.name).map((s) => ({ text: s.name, skipped: false }));
  return tasks.length ? tasks : [{ text: "Finished the chapter", skipped: false }];
});
const next = computed(() => {
  const chapter = lab.state!.chapters[lab.state!.current];
  return trackDone(lab.state!) || !chapter || chapter.index === props.chapter.index ? null : chapter;
});
const rendered = computed(() => renderChapter(props.chapter));
const wrapUp = computed(() =>
  props.chapter.sections.flatMap((s, i) =>
    s.kind === "why" || s.kind === "more" ? [{ title: s.title, why: s.kind === "why", html: rendered.value.html[i]! }] : [],
  ),
);
onMounted(() => go.value?.focus({ preventScroll: true }));
</script>

<template>
  <section id="complete" class="view" aria-labelledby="completeTitle">
    <TrackStyles :css="rendered.css" />
    <div class="wrap">
      <div class="panel">
        <div class="top">
          <span class="big"><AppIcon name="check" /></span>
          <div>
            <span class="eyebrow">{{ wholeTrack ? "Track complete" : `Chapter ${chapter.index + 1} complete` }}</span>
            <h2 id="completeTitle" :lang="wholeTrack ? undefined : chapter.language">{{ wholeTrack ? lab.state!.title : chapterName(chapter) }}</h2>
          </div>
        </div>
        <div class="grid">
          <div>
            <p class="label">What you did</p>
            <ul class="did" :lang="chapter.language">
              <li v-for="(line, i) in done" :key="i" :class="{ skipped: line.skipped }">
                <AppIcon :name="line.skipped ? 'skipped' : 'check'" /><span>{{ line.text }}</span>
                <span v-if="line.skipped" class="tag">skipped</span>
              </li>
            </ul>
          </div>
          <div v-if="next">
            <p class="label">Up next</p>
            <span class="next" :lang="lab.state!.language">{{ next.index + 1 }} · {{ chapterName(next) }}</span>
          </div>
        </div>
        <div v-if="wrapUp.length" class="why" :lang="chapter.language">
          <details v-for="(s, i) in wrapUp" :key="i" :open="i === 0 && s.why">
            <summary>{{ s.title }}</summary>
            <TrackContent :html="s.html" />
          </details>
        </div>
        <div class="foot">
          <button ref="go" type="button" class="btn primary" @click="session.leaveComplete">{{ next ? "Continue" : "Back to the lab" }}</button>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
#complete { background: var(--page); }
#complete .wrap { min-height: 100%; display: flex; align-items: center; justify-content: center; padding: 40px 24px; }
#complete .panel { width: 100%; max-width: 900px; background: var(--surface); border: 1px solid var(--line);
  border-radius: 18px; overflow: hidden; box-shadow: var(--shadow); }
#complete .top { background: var(--bar); color: var(--bar-ink); padding: 32px 40px; display: flex; gap: 24px; align-items: center; }
#complete .big { width: 64px; height: 64px; flex: none; border-radius: 32px; background: var(--go); color: #0c322c;
  display: grid; place-items: center; }
#complete .big svg.i { width: 32px; height: 32px; stroke-width: 2.6; }
#complete .eyebrow { font-size: 14px; letter-spacing: .1em; text-transform: uppercase; color: var(--bar-accent); }
#complete h2 { margin: 4px 0 0; font-size: 30px; line-height: 1.2; font-weight: 700; }
#complete .grid { padding: 28px 40px; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 32px; }
#complete .label { font-size: 13px; letter-spacing: .06em; text-transform: uppercase; color: var(--ink-2); margin: 0 0 10px; }
#complete ul.did { margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 8px; }
#complete ul.did li { display: flex; gap: 10px; align-items: baseline; font-size: 16px; line-height: 1.4; }
#complete ul.did svg.i { color: var(--link); stroke-width: 2.6; transform: translateY(2px); }
#complete ul.did li.skipped { color: var(--ink-2); }
#complete ul.did li.skipped svg.i { color: var(--ink-2); stroke-width: 2; }
#complete ul.did li .tag { font-size: 12px; letter-spacing: .04em; text-transform: uppercase; color: var(--ink-2); border: 1px solid var(--line); border-radius: 999px; padding: 1px 8px; }
#complete .next { font-size: 22px; font-weight: 650; }
#complete .why { padding: 0 40px 8px; }
#complete .why details { border-top: 1px solid var(--line); padding: 10px 0; }
#complete .why summary { cursor: pointer; font-weight: 650; }
#complete .foot { padding: 18px 40px 28px; display: flex; gap: 16px; align-items: center; border-top: 1px solid var(--line); }
@media (max-width: 1100px) { #complete .grid { grid-template-columns: minmax(0, 1fr); } }
</style>
