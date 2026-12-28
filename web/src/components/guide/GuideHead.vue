<script setup lang="ts">
import AppIcon from "@/components/ui/AppIcon.vue";
import { usePreferences } from "@/stores/preferences";

defineProps<{ meta: string }>();
const preferences = usePreferences();
</script>

<template>
  <div id="guideHead">
    <span id="guideMeta">{{ meta }}</span>
    <div class="tools">
      <slot />
      <button id="foldBtn" class="iconbtn" type="button" title="Fold the guide" aria-label="Fold the guide" @click="preferences.foldGuide(true)">
        <AppIcon name="left" />
      </button>
    </div>
  </div>
</template>

<style scoped>
#guideHead { display: flex; align-items: center; gap: 10px; padding: 12px 16px 10px 20px; border-bottom: 1px solid var(--line); }
#guideMeta { font-size: 13px; color: var(--ink-2); }
#guideHead .tools { margin-left: auto; display: flex; gap: 6px; }
</style>
