<script setup lang="ts">
import AppIcon from "./AppIcon.vue";

defineProps<{
  kind: "good" | "bad";
  title: string;
  detail?: string;
  /** Small text at the end of the title line. */
  aside?: string;
  output?: string;
}>();
</script>

<template>
  <div class="card" :class="kind">
    <span class="ic"><AppIcon :name="kind === 'good' ? 'check' : 'alert'" /></span>
    <span class="t">{{ title }}<span v-if="aside" class="count">{{ aside }}</span></span>
    <span v-if="detail" class="d">{{ detail }}</span>
    <pre v-if="output" class="output">{{ output }}</pre>
  </div>
</template>
