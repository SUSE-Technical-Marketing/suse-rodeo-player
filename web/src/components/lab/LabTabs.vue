<script setup lang="ts">
import { useTemplateRef } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import type { IconName } from "@/lib/icons";
import { useTabs } from "@/stores/tabs";

const ICON: Record<string, IconName> = { terminal: "terminal", code: "code" };

const store = useTabs();
const bar = useTemplateRef<HTMLElement>("bar");

/** Arrow keys walk through a tab list, as screen reader users expect. */
function walk(by: number): void {
  const count = store.tabs.length;
  store.show((store.activeIndex + by + count) % count);
  (bar.value?.children[store.activeIndex] as HTMLElement | undefined)?.focus();
}
</script>

<template>
  <div id="tabbar">
    <div id="tabs" ref="bar" role="tablist" aria-label="Lab tabs" @keydown.left.prevent="walk(-1)" @keydown.right.prevent="walk(1)">
      <button
        v-for="(tab, i) in store.tabs" :key="tab.index" type="button" role="tab" class="tab" :class="{ active: i === store.activeIndex }"
        :aria-selected="i === store.activeIndex" :tabindex="i === store.activeIndex ? 0 : -1" @click="store.open(i)"
      >
        <AppIcon :name="ICON[tab.type] ?? 'service'" />{{ tab.title }}
      </button>
    </div>
    <div v-if="store.active?.url" id="tabTools">
      <button v-if="!store.active.new_window" class="iconbtn bare" type="button" title="Reload this tab" aria-label="Reload this tab" @click="store.reload"><AppIcon name="reload" /></button>
      <a v-if="!(store.active.type in ICON)" class="iconbtn bare" :href="store.active.url" target="_blank" rel="noopener" title="Open in a new browser tab" aria-label="Open in a new browser tab"><AppIcon name="popout" /></a>
    </div>
  </div>
</template>

<style scoped>
#tabbar { display: flex; align-items: flex-end; gap: 4px; height: 48px; padding: 0 10px; background: var(--surface);
  border-bottom: 1px solid var(--line); min-width: 0; }
#tabs { display: flex; gap: 2px; overflow-x: auto; min-width: 0; scrollbar-width: none; }
#tabs .tab { display: inline-flex; align-items: center; gap: 8px; height: 44px; border: 0; border-bottom: 3px solid transparent;
  background: transparent; cursor: pointer; padding: 0 14px; font-size: 14px; color: var(--ink-2); white-space: nowrap; }
#tabs .tab:hover { color: var(--ink); }
#tabs .tab.active { border-bottom-color: var(--go); color: var(--ink); font-weight: 650; }
#tabTools { display: flex; gap: 2px; margin-left: auto; align-self: center; }
</style>
