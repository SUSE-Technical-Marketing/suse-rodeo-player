<script setup lang="ts">
import { computed } from "vue";
import PrimaryButton from "@/components/guide/PrimaryButton.vue";
import { moveFailure } from "@/lib/chapters";
import { stepLabel, stepName } from "@/lib/steps";
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { usePreferences } from "@/stores/preferences";
import FloatingCard from "./FloatingCard.vue";

const guide = useGuide();
const lab = useLab();
const preferences = usePreferences();

const step = computed(() => {
  const chapter = guide.chapter;
  const s = chapter?.steps[guide.step];
  return chapter && s ? { label: stepLabel(s, guide.step), name: stepName(s, chapter), count: chapter.steps.length } : null;
});
const note = computed(() => {
  if (guide.failure) return "Not passed yet. Open the guide to see what the check found.";
  return moveFailure(lab.state!) ? "That step did not finish. Open the guide for details." : "";
});
function openGuide(): void {
  preferences.foldGuide(false);
  guide.openStep(guide.step);
}
</script>

<template>
  <FloatingCard
    v-if="step" :tag="`${step.label} of ${step.count}`" :name="step.name" :excerpt="guide.stepExcerpt"
    :small="`${step.label} · ${step.name}`" :note="note" :failed="!!guide.failure"
  >
    <button type="button" class="btn outline" @click="openGuide">Open guide</button>
    <PrimaryButton />
  </FloatingCard>
</template>
