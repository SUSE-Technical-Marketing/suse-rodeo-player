<script setup lang="ts">
import { useTemplateRef } from "vue";
import { MIN_GUIDE_WIDTH, usePreferences } from "@/stores/preferences";

const KEY_STEP = 24;

const dragging = defineModel<boolean>("dragging", { required: true });
const preferences = usePreferences();
const bar = useTemplateRef<HTMLElement>("bar");

/** The guide starts where the panel before this bar starts. */
const guide = () => bar.value!.previousElementSibling!.getBoundingClientRect();

function start(e: PointerEvent): void {
  e.preventDefault();
  bar.value!.setPointerCapture(e.pointerId);
  dragging.value = true;
}
function move(e: PointerEvent): void {
  if (dragging.value) preferences.resizeGuide(e.clientX - guide().left);
}
function nudge(by: number): void {
  preferences.resizeGuide(guide().width + by);
}
</script>

<template>
  <div
    id="splitter" ref="bar" role="separator" aria-orientation="vertical" aria-label="Resize the guide" tabindex="0"
    title="Drag to resize. Double-click to reset." :aria-valuemin="MIN_GUIDE_WIDTH" :aria-valuenow="preferences.guideWidth ?? 460"
    :class="{ dragging }"
    @pointerdown="start" @pointermove="move" @pointerup="dragging = false" @pointercancel="dragging = false"
    @dblclick="preferences.resizeGuide(null)"
    @keydown.left.prevent="nudge(-KEY_STEP)" @keydown.right.prevent="nudge(KEY_STEP)"
  />
</template>

<style scoped>
#splitter { cursor: col-resize; background: var(--page); border-left: 1px solid var(--line); position: relative;
  touch-action: none; }
#splitter::after { content: ""; position: absolute; left: 2px; top: 50%; width: 3px; height: 36px; margin-top: -18px;
  border-radius: 2px; background: var(--line-2); }
#splitter:hover::after, #splitter:focus-visible::after, #splitter.dragging::after { background: var(--go); }
</style>
