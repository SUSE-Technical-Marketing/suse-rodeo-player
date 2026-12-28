<script setup lang="ts">
import { computed, useTemplateRef, watch } from "vue";
import type { Step } from "@/api/types";
import AppIcon from "@/components/ui/AppIcon.vue";
import StatusCard from "@/components/ui/StatusCard.vue";
import TrackContent from "@/components/ui/TrackContent.vue";
import { scrollBehavior } from "@/lib/motion";
import { stepBadge, stepLabel, stepName } from "@/lib/steps";
import { useGuide } from "@/stores/guide";

const props = defineProps<{ step: Step; index: number }>();
const guide = useGuide();
const card = useTemplateRef<HTMLElement>("card");

const open = computed(() => guide.stepOpen && guide.step === props.index);
const done = computed(() => guide.isDone(props.index));
const failure = computed(() => (guide.failure?.step === props.index ? guide.failure : null));
const parts = computed(() =>
  props.step.sections.map((i) => {
    const section = guide.chapter!.sections[i]!;
    return { title: section.kind === "section" ? section.title : "", html: guide.rendered!.html[i]! };
  }),
);
const isLast = computed(() => props.index >= guide.chapter!.steps.length - 1);

watch(open, (now) => now && card.value?.scrollIntoView({ block: "start", behavior: scrollBehavior() }), { flush: "post" });
// A failed check shows first in the card, so bring the card's top into view.
watch(() => failure.value?.key, (now) => now && card.value?.scrollIntoView({ block: "start", behavior: scrollBehavior() }), { flush: "post" });
</script>

<template>
  <section ref="card" class="step" :class="[step.kind, { open, done, failed: failure }]">
    <button class="stephead" type="button" :aria-expanded="open" @click="guide.toggleStep(index)">
      <span class="badge"><AppIcon v-if="done" name="check" /><template v-else>{{ stepBadge(step, index) }}</template></span>
      <span>
        <span class="tag">{{ stepLabel(step, index) }}</span><br>
        <span class="sname">{{ stepName(step, guide.chapter!) }}</span>
      </span>
      <AppIcon name="down" class="chev" />
    </button>
    <div class="sbody">
      <div class="sresult" aria-live="polite">
        <StatusCard
          v-if="failure" kind="bad" title="Not passed yet" :aside="`Attempt ${failure.attempt}`" :output="failure.output"
          :detail="failure.timedOut ? 'The check ran out of time. Try again in a moment.'
            : 'Here is what the check found. Fix it in the lab, then check again.'"
        />
      </div>
      <template v-for="(part, i) in parts" :key="i">
        <h3 v-if="part.title">{{ part.title }}</h3>
        <TrackContent :html="part.html" />
      </template>
      <div v-if="!guide.passed || !isLast" class="stepfoot">
        <button v-if="!guide.passed" class="btn outline small" type="button" @click="guide.toggleDone(index)">
          {{ done ? "Done · undo" : "Mark as done" }}
        </button>
        <button v-if="!isLast" class="btn quiet small" type="button" @click="guide.openStep(index + 1)">Next step</button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.step { border: 1px solid var(--line); border-radius: var(--r-md); background: var(--surface); }
.step > .stephead { width: 100%; border: 0; background: transparent; text-align: left; }
.step .badge { width: 26px; height: 26px; flex: none; border-radius: 13px; display: grid; place-items: center;
  border: 1.5px solid var(--line-2); color: var(--ink-2); font-size: 13px; font-weight: 700; }
.step.optional .badge { border-style: dashed; }
.step.done .badge { background: var(--go); border-color: var(--go); color: var(--go-ink); }
.step.done .badge svg.i { width: 14px; height: 14px; stroke-width: 3; }
.step .sname { font-size: 15px; color: var(--ink-2); line-height: 1.35; }
.step.open { border: 2px solid var(--go); }
.step.open .sname { font-weight: 650; color: var(--ink); font-size: 16px; }
.step.open.failed { border-color: var(--warn-fill); }
.step .sbody { padding: 2px 16px 14px; }
.step .sresult:has(.card) { margin: 4px 0 14px; }
.step:not(.open) .sbody { display: none; }
.step .stepfoot { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-top: 12px; padding-top: 12px;
  border-top: 1px solid var(--line); }
</style>
