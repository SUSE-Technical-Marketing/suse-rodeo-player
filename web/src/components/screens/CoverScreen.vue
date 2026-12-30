<script setup lang="ts">
// A chapter's opening: its name, mission and story, to read while its setup runs.
import { computed, nextTick, watch, useTemplateRef } from "vue";
import TroubleshootButton from "@/components/troubleshoot/TroubleshootButton.vue";
import StatusCard from "@/components/ui/StatusCard.vue";
import TrackContent from "@/components/ui/TrackContent.vue";
import { barrier } from "@/lib/flow";
import { chapterName, moveFailure } from "@/lib/chapters";
import { taskCount } from "@/lib/steps";
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { useProgress } from "@/stores/progress";
import { useSession } from "@/stores/session";

const guide = useGuide();
const lab = useLab();
const session = useSession();
const start = useTemplateRef<HTMLButtonElement>("start");

const chapter = computed(() => guide.chapter!);
const story = computed(() => {
  const i = chapter.value.sections.findIndex((s) => s.kind === "cover");
  return i < 0 ? "" : guide.rendered!.html[i]!;
});
const level = computed(() => {
  const d = chapter.value.difficulty;
  return d && d[0]!.toUpperCase() + d.slice(1);
});
const progress = useProgress();
const blocked = computed(() => barrier(lab.state!, guide.readingCurrent) !== null);
const failed = computed(() => blocked.value && lab.state!.setup === "failed");
const why = computed(() => session.error || moveFailure(lab.state!) || "It failed, or was stopped before it was done.");
const starting = computed(() => guide.readingCurrent && !progress.coverSeen(chapter.value.index));
watch(blocked, async (is) => {
  await nextTick();
  if (!is) start.value?.focus({ preventScroll: true });
}, { immediate: true });
</script>

<template>
  <section id="cover" class="view" aria-labelledby="coverTitle">
    <div class="wrap">
      <div class="col">
        <span class="eyebrow">Chapter {{ chapter.number ?? chapter.index + 1 }}</span>
        <h2 id="coverTitle">{{ chapterName(chapter) }}</h2>
        <p v-if="chapter.teaser" class="lead">{{ chapter.teaser }}</p>
        <div class="stats">
          <div><span>Your mission</span><span>{{ taskCount(chapter.steps) }}</span></div>
          <div v-if="level"><span>Level</span><span>{{ level }}</span></div>
        </div>
        <div class="row">
          <button ref="start" type="button" class="btn primary" :disabled="blocked" @click="session.leaveCover">{{ starting ? "Start mission" : "Continue mission" }}</button>
          <button v-if="failed" type="button" class="btn outline" @click="session.run('enter')">Try the setup again</button>
          <span v-else-if="blocked" class="note" role="status"><span class="spin" />Setting up this chapter. The button turns on when that is done.</span>
          <button v-else-if="story" type="button" class="linkbtn" @click="session.leaveCover">Skip the story, show me the tasks</button>
          <TroubleshootButton v-if="blocked" />
        </div>
        <StatusCard v-if="failed" kind="bad" title="The setup of this chapter failed" :detail="why" />
        <TrackContent v-if="story" class="story" :html="story" />
      </div>
    </div>
  </section>
</template>

<style scoped>
#cover { background: var(--bar); color: var(--bar-ink); }
#cover .wrap { min-height: 100%; display: flex; align-items: flex-start; padding: clamp(40px, 9vh, 96px) clamp(24px, 8vw, 120px) 64px; }
#cover .col { display: flex; flex-direction: column; gap: 24px; max-width: 780px; }
#cover .eyebrow { font-size: 15px; letter-spacing: .14em; text-transform: uppercase; color: var(--bar-accent); font-weight: 650; }
#cover h2 { margin: 0; font-size: clamp(44px, 6vw, 84px); line-height: 1; font-weight: 750; letter-spacing: -.02em; }
#cover .lead { margin: 0; font-size: 22px; line-height: 1.45; color: #d4e6df; }
#cover .stats { display: flex; gap: 40px; flex-wrap: wrap; padding: 18px 0; border-top: 1px solid var(--bar-line);
  border-bottom: 1px solid var(--bar-line); }
#cover .stats div { display: flex; flex-direction: column; gap: 2px; }
#cover .stats span:first-child { font-size: 13px; color: #a7c7bc; }
#cover .stats span:last-child { font-size: 19px; font-weight: 650; }
#cover .story { color: #e2efea; font-size: 16px; margin-top: 16px; padding-top: 28px; border-top: 1px solid var(--bar-line); }
#cover .story :deep(a) { color: var(--bar-accent); }
#cover .row { gap: 20px; }
#cover .note { display: inline-flex; align-items: center; gap: 10px; color: #d4e6df; font-size: 15px; }
#cover .btn.primary { min-height: 56px; font-size: 18px; padding: 0 32px; }
#cover .linkbtn { background: none; border: 0; color: var(--bar-accent); font-size: 16px; text-decoration: underline;
  text-underline-offset: 3px; cursor: pointer; padding: 8px 0; }
</style>
