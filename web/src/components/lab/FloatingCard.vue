<script setup lang="ts">
// The card over the lab while the guide is folded; it can shrink to a pill.
import AppIcon from "@/components/ui/AppIcon.vue";
import { usePreferences } from "@/stores/preferences";

defineProps<{ tag: string; name: string; excerpt: string; small: string; note?: string; failed?: boolean }>();
const preferences = usePreferences();
</script>

<template>
  <section id="float" aria-label="Current step" :class="{ failed, mini: preferences.smallCard }">
    <button v-if="preferences.smallCard" id="floatOpen" type="button" @click="preferences.shrinkCard(false)">
      <AppIcon name="guide" /><span>{{ small }}</span>
    </button>
    <template v-else>
      <div class="fhead">
        <span class="tag">{{ tag }}</span>
        <span class="spacer" />
        <button id="floatMin" class="iconbtn bare" type="button" title="Make it small" aria-label="Make the step card small" @click="preferences.shrinkCard(true)">
          <AppIcon name="minus" />
        </button>
      </div>
      <span class="fname">{{ name }}</span>
      <span class="fexcerpt">{{ excerpt }}</span>
      <span v-if="note" class="fnote">{{ note }}</span>
      <div class="row"><slot /></div>
    </template>
  </section>
</template>

<style scoped>
#float { position: absolute; right: 24px; bottom: 24px; width: 360px; max-width: calc(100% - 48px); z-index: 3;
  background: var(--surface); color: var(--ink); border: 1px solid var(--line); border-radius: var(--r-lg);
  box-shadow: var(--shadow); padding: 16px 18px 18px; display: flex; flex-direction: column; gap: 8px; }
#float.failed { border: 2px solid var(--warn-fill); }
#float .fhead { display: flex; align-items: center; gap: 8px; }
#float .fname { font-size: 18px; font-weight: 650; line-height: 1.25; }
#float .fexcerpt { font-size: 14px; line-height: 1.5; color: var(--ink-2); }
#float .fnote { font-size: 13px; color: var(--warn); font-weight: 600; }
.row > :slotted(.btn) { flex: 1; min-width: 0; }
#float.mini { width: auto; padding: 0; border-radius: 999px; }
#floatOpen { display: inline-flex; border: 0; background: transparent; padding: 10px 16px; gap: 8px;
  align-items: center; cursor: pointer; font-weight: 600; font-size: 14px; }
</style>
