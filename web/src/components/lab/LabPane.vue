<script setup lang="ts">
import { useLab } from "@/stores/lab";
import { usePreferences } from "@/stores/preferences";
import { useTabs } from "@/stores/tabs";
import EditorPane from "@/components/editor/EditorPane.vue";
import TerminalPane from "@/components/terminal/TerminalPane.vue";
import LabFrame from "./LabFrame.vue";
import LabTabs from "./LabTabs.vue";
import NewWindowPane from "./NewWindowPane.vue";
import OpenLabCard from "./OpenLabCard.vue";
import StepFloat from "./StepFloat.vue";

const lab = useLab();
const preferences = usePreferences();
const tabs = useTabs();
</script>

<template>
  <section id="lab" aria-label="Lab">
    <LabTabs />
    <div id="frames">
      <template v-for="tab in tabs.opened" :key="tab.url">
        <EditorPane v-if="tab.type === 'code'" v-show="tab.url === tabs.active?.url" :tab="tab" :active="tab.url === tabs.active?.url" />
        <TerminalPane v-else-if="tab.type === 'terminal'" v-show="tab.url === tabs.active?.url" :tab="tab" />
        <NewWindowPane v-else-if="tab.new_window" v-show="tab.url === tabs.active?.url" :tab="tab" />
        <LabFrame v-else v-show="tab.url === tabs.active?.url" :tab="tab" />
      </template>
      <p v-if="tabs.active && !tabs.active.url" class="empty">This tab is not set up on this lab.</p>
    </div>
    <template v-if="preferences.guideFolded">
      <StepFloat v-if="lab.hasTrack" />
      <OpenLabCard v-else />
    </template>
  </section>
</template>

<style scoped>
#lab { display: grid; grid-template-rows: auto minmax(0, 1fr); min-height: 0; min-width: 0; background: var(--page);
  position: relative; }
#frames { position: relative; min-height: 0; }
.empty { position: absolute; inset: 0; margin: 0; display: grid; place-content: center; padding: 24px; color: var(--ink-2); }
</style>
