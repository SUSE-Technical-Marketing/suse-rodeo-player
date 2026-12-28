<script setup lang="ts">
import type { SaveState } from "@/lib/autosave";

defineProps<{ state: SaveState; problem: string }>();
const WORDS: Record<SaveState, string> = {
  saved: "Saved", unsaved: "Saving…", saving: "Saving…", failed: "Not saved", conflict: "Not saved",
};
</script>

<template>
  <span class="save" :class="{ bad: state === 'failed' || state === 'conflict' }" role="status">
    {{ WORDS[state] }}<template v-if="state === 'failed'">: {{ problem }}. Trying again…</template>
  </span>
</template>

<style scoped>
.save { font-size: 12.5px; color: var(--ink-3); }
.save.bad { color: var(--warn); font-weight: 600; }
</style>
