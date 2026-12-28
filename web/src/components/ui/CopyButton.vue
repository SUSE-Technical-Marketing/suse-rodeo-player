<script setup lang="ts">
import { ref } from "vue";
import { copyText } from "@/lib/clipboard";
import AppIcon from "./AppIcon.vue";

const props = defineProps<{ text: string; label: string }>();
const copied = ref(false);

async function copy(): Promise<void> {
  if (!(await copyText(props.text))) return;
  copied.value = true;
  setTimeout(() => (copied.value = false), 1400);
}
</script>

<template>
  <button type="button" class="copy" :class="{ copied }" :title="label" :aria-label="label" @click="copy">
    <AppIcon :name="copied ? 'check' : 'copy'" />
  </button>
</template>

<style scoped>
.copy { border: 0; background: transparent; padding: 2px 4px; }
</style>
