<script setup lang="ts">
// A track's own <style> blocks. They style every section of the chapter, so
// they live once in the page, outside any card that can be closed. In @scope
// they stay out of the rest of the page: a track's "* { font-family }" made the
// terminal unreadable. An @import is not valid in there, so the browser skips it:
// a lab may have no internet, and the page has the SUSE fonts itself.
defineProps<{ css: string }>();
</script>

<template>
  <component :is="'style'" v-if="css">@scope (.content) { {{ css }} }</component>
</template>
