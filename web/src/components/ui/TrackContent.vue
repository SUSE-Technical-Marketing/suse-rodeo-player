<script setup lang="ts">
// The one place track HTML enters the page. `html` must come from lib/content.
import { onMounted, useTemplateRef, watch } from "vue";
import { useContentActions } from "@/composables/useContentActions";
import { fixContrast } from "@/lib/contrast";
import { usePreferences } from "@/stores/preferences";

const props = defineProps<{ html: string }>();
const preferences = usePreferences();
const box = useTemplateRef<HTMLElement>("box");
const { onClick } = useContentActions();

function repaint(): void {
  if (box.value) fixContrast(box.value);
}
onMounted(repaint);
watch([() => props.html, () => preferences.dark], repaint, { flush: "post" });
</script>

<template>
  <div ref="box" class="content" @click="onClick" v-html="html" />
</template>
