<script setup lang="ts">
// The guide of a lab with a track: the chapter on screen and its actions.
import { computed, useTemplateRef, watch } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import FoldCard from "@/components/ui/FoldCard.vue";
import TrackContent from "@/components/ui/TrackContent.vue";
import TrackStyles from "@/components/ui/TrackStyles.vue";
import type { SectionKind } from "@/api/types";
import { taskCount } from "@/lib/steps";
import { useGuide } from "@/stores/guide";
import { useSession } from "@/stores/session";
import ChapterActions from "./ChapterActions.vue";
import GuideHead from "./GuideHead.vue";
import ReadingBanner from "./ReadingBanner.vue";
import StepCard from "./StepCard.vue";

const guide = useGuide();
const session = useSession();
const body = useTemplateRef<HTMLElement>("body");

function sections(...kinds: SectionKind[]) {
  return (guide.chapter?.sections ?? []).flatMap((s, i) =>
    kinds.includes(s.kind) ? [{ title: s.title, html: guide.rendered!.html[i]! }] : [],
  );
}
const credentials = computed(() => sections("credentials"));
const wrapUp = computed(() => sections("why", "more"));
const hasStory = computed(() => sections("cover").length > 0 || !!guide.chapter?.teaser);

watch(() => guide.chapter?.index, () => body.value?.scrollTo(0, 0), { flush: "post" });
</script>

<template>
  <GuideHead :meta="guide.chapter ? `Chapter ${guide.chapter.index + 1} · ${taskCount(guide.chapter.steps)}` : ''">
    <button
      v-if="hasStory" id="storyBtn" class="iconbtn" type="button" title="The chapter's story"
      aria-label="Show the chapter's story" @click="session.showCover"
    >
      <AppIcon name="story" />
    </button>
  </GuideHead>
  <ReadingBanner v-if="guide.chapter && !guide.readingCurrent" />
  <div id="guideBody" ref="body" tabindex="-1" :lang="guide.chapter?.language">
    <template v-if="guide.chapter && guide.rendered">
      <TrackStyles :css="guide.rendered.css" />
      <!-- Open on the first chapter; later chapters keep it one click away. -->
      <FoldCard v-for="(c, i) in credentials" :key="`${guide.chapter.index}-${i}`" :title="c.title" :open="guide.chapter.index === 0">
        <TrackContent :html="c.html" />
      </FoldCard>
      <StepCard v-for="(s, i) in guide.chapter.steps" :key="`${guide.chapter.index}-${i}`" :step="s" :index="i" />
      <FoldCard v-if="wrapUp.length" :key="guide.chapter.index" title="About this chapter">
        <template v-for="(s, i) in wrapUp" :key="i">
          <h3>{{ s.title }}</h3>
          <TrackContent :html="s.html" />
        </template>
      </FoldCard>
    </template>
  </div>
  <ChapterActions />
</template>

<style scoped>
#guideBody { overflow: auto; padding: 16px 18px 28px; display: flex; flex-direction: column; gap: 10px; }
#guideBody:focus { outline: none; }
#guideBody { flex: 1; min-height: 0; }
</style>
