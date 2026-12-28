<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useTemplateRef } from "vue";
import { useTabs, type OpenTab } from "@/stores/tabs";

const SLOW_MS = 10_000;

const props = defineProps<{ tab: OpenTab }>();
const store = useTabs();
const frame = useTemplateRef<HTMLIFrameElement>("frame");
const loaded = ref(false);
const slow = ref(false);

const timer = setTimeout(() => (slow.value = true), SLOW_MS);
function onLoad(): void {
  clearTimeout(timer);
  loaded.value = true;
}
onMounted(() => store.registerFrame(props.tab.url, frame.value));
onBeforeUnmount(() => {
  clearTimeout(timer);
  store.registerFrame(props.tab.url, null);
});
</script>

<template>
  <div class="frame">
    <iframe ref="frame" :src="tab.url" :title="tab.title" allow="clipboard-read; clipboard-write" @load="onLoad" />
    <div v-if="!loaded" class="loading">
      <span class="spin" /><span>Opening {{ tab.title }}…</span>
      <p v-if="slow">Still blank? Reload it, or <a :href="tab.url" target="_blank" rel="noopener">open it in a new tab</a>.</p>
    </div>
  </div>
</template>

<style scoped>
.frame { position: absolute; inset: 0; }
iframe { display: block; width: 100%; height: 100%; border: 0; background: var(--frame-bg); }
.loading { position: absolute; inset: 0; display: grid; place-content: center; justify-items: center; gap: 12px;
  text-align: center; padding: 24px; color: var(--ink-2); background: var(--page); font-size: 14px; }
.loading a { color: var(--link); }
.loading p { margin: 0; }
</style>
