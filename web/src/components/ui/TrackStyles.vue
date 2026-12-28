<script setup lang="ts">
// A track's own <style> blocks. They style every section of the chapter, so
// they live once in the page, outside any card that can be closed.
defineProps<{ css: string }>();
</script>

<template>
  <component :is="'style'" v-if="css">{{ css }}</component>
</template>
