<script setup lang="ts">
// The working view: steps rail, guide panel and the lab beside it.
import { ref } from "vue";
import GuideSplitter from "@/components/guide/GuideSplitter.vue";
import OpenLabGuide from "@/components/guide/OpenLabGuide.vue";
import StepRail from "@/components/guide/StepRail.vue";
import TrackGuide from "@/components/guide/TrackGuide.vue";
import LabPane from "@/components/lab/LabPane.vue";
import { useLab } from "@/stores/lab";
import { usePreferences } from "@/stores/preferences";

const lab = useLab();
const preferences = usePreferences();
const dragging = ref(false);
</script>

<template>
  <div
    class="work"
    :class="{ folded: preferences.guideFolded, dragging }"
    :style="preferences.guideWidth ? { '--guide': `${preferences.guideWidth}px` } : undefined"
  >
    <StepRail />
    <section id="guide" aria-label="Guide">
      <TrackGuide v-if="lab.hasTrack" />
      <OpenLabGuide v-else />
    </section>
    <GuideSplitter v-model:dragging="dragging" />
    <LabPane />
  </div>
</template>

<style scoped>
/* The guide never takes the lab's last 420px. */
.work { height: 100%; display: grid; min-height: 0; position: relative;
  grid-template-columns: 64px minmax(340px, min(var(--guide, 460px), 100vw - 492px)) 8px minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr); }
#guide { display: flex; flex-direction: column; min-height: 0; min-width: 0; background: var(--surface); }
/* Placed by name: the guide leaves the grid on a narrow window. */
.work > #rail { grid-column: 1; }
.work > #guide { grid-column: 2; }
.work > #splitter { grid-column: 3; }
.work > #lab { grid-column: 4; }
.folded { grid-template-columns: 64px 0 0 minmax(0, 1fr); }
.folded > #guide, .folded > #splitter { visibility: hidden; overflow: hidden; }
.dragging { cursor: col-resize; user-select: none; }
.dragging :deep(iframe) { pointer-events: none; }

@media (max-width: 900px) {
  /* No room for both: the guide lies over the lab. */
  .work { grid-template-columns: 64px 0 0 minmax(0, 1fr); }
  .work:not(.folded) > #guide { grid-column: 1 / -1; position: absolute; z-index: 5; left: 64px; top: 0; bottom: 0;
    width: min(460px, 100% - 64px); box-shadow: var(--shadow); }
  .work > #splitter { visibility: hidden; }
}
</style>
