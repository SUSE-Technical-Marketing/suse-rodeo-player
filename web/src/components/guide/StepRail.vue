<script setup lang="ts">
import { computed } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { stepBadge, stepLabel, stepName } from "@/lib/steps";
import { useGuide } from "@/stores/guide";
import { usePreferences } from "@/stores/preferences";

const guide = useGuide();
const preferences = usePreferences();
const label = computed(() => (preferences.guideFolded ? "Open the guide" : "Fold the guide"));

const steps = computed(() => {
  const chapter = guide.chapter;
  if (!chapter) return [];
  return chapter.steps.map((step, i) => {
    const done = guide.isDone(i);
    const failed = !done && guide.failure?.step === i;
    const current = !done && !failed && guide.step === i;
    const state = done ? ", done" : failed ? ", not passed yet" : current ? ", current" : "";
    return {
      badge: stepBadge(step, i), done, classes: [step.kind, { done, failed, current }],
      label: `${stepLabel(step, i)}: ${stepName(step, chapter)}${state}`,
    };
  });
});

function open(index: number): void {
  preferences.foldGuide(false);
  guide.openStep(index);
}
</script>

<template>
  <nav id="rail" aria-label="Chapter steps">
    <button
      id="guideBtn" class="railbtn square" type="button" aria-controls="guide" :class="{ on: !preferences.guideFolded }"
      :aria-expanded="!preferences.guideFolded" :title="label" :aria-label="label"
      @click="preferences.foldGuide(!preferences.guideFolded)"
    >
      <AppIcon name="guide" />
    </button>
    <template v-if="steps.length">
      <span class="sep" aria-hidden="true" />
      <button v-for="(s, i) in steps" :key="i" class="railbtn" type="button" :class="s.classes" :title="s.label" :aria-label="s.label" @click="open(i)">
        <AppIcon v-if="s.done" name="check" /><template v-else>{{ s.badge }}</template>
      </button>
    </template>
  </nav>
</template>

<style scoped>
#rail { display: flex; flex-direction: column; align-items: center; gap: 10px; padding: 14px 0; background: var(--surface);
  border-right: 1px solid var(--line); overflow-y: auto; scrollbar-width: none; }
#rail .sep { width: 28px; height: 1px; background: var(--line); margin: 2px 0; flex: none; }
.railbtn { width: 44px; height: 44px; flex: none; border-radius: 22px; border: 1px solid var(--line-2);
  background: var(--surface); color: var(--ink-2); font-size: 15px; display: grid; place-items: center; cursor: pointer; }
.railbtn:hover { border-color: var(--go); color: var(--ink); }
.railbtn.square { border-radius: var(--r-md); }
.railbtn.square.on { background: var(--go-soft); border-color: var(--go); color: var(--ink); }
.railbtn.done { background: var(--go); border-color: var(--go); color: var(--go-ink); }
.railbtn.done svg.i { stroke-width: 2.6; }
.railbtn.current { border: 2px solid var(--go); color: var(--ink); font-weight: 700; }
.railbtn.optional { border-style: dashed; }
.railbtn.failed { border: 2px solid var(--warn-fill); color: var(--ink); font-weight: 700; }
</style>
