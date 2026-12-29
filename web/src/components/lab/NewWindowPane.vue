<script setup lang="ts">
import AppIcon from "@/components/ui/AppIcon.vue";
import type { OpenTab } from "@/stores/tabs";

/** For a site that does not work inside this page. */
defineProps<{ tab: OpenTab }>();
</script>

<template>
  <div class="pane" role="group" :aria-label="tab.title">
    <p>{{ tab.title }} opens in a browser tab of its own.</p>
    <a class="btn primary" :href="tab.url" target="_blank" rel="noopener"><AppIcon name="popout" />Open {{ tab.title }}</a>
  </div>
</template>

<style scoped>
.pane { position: absolute; inset: 0; display: grid; place-content: center; justify-items: center; gap: 16px;
  padding: 24px; text-align: center; color: var(--ink-2); background: var(--page); }
.pane p { margin: 0; }
</style>
