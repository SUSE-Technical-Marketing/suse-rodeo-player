<script setup lang="ts">
import AppIcon from "./AppIcon.vue";

defineProps<{ title: string; open?: boolean }>();
</script>

<template>
  <details class="gcard" :open="open">
    <summary><span class="gtitle">{{ title }}</span><AppIcon name="down" class="chev" /></summary>
    <div class="gbody"><slot /></div>
  </details>
</template>
