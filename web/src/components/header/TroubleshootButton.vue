<script setup lang="ts">
// Always at hand, but only where the lab's configuration gives it: it shows passwords.
import AppIcon from "@/components/ui/AppIcon.vue";
import { useLab } from "@/stores/lab";
import { useTroubleshoot } from "@/stores/troubleshoot";

const lab = useLab();
const panel = useTroubleshoot();
</script>

<template>
  <button
    v-if="lab.state!.troubleshoot" id="troubleshootBtn" class="barbtn" type="button" title="Script logs and root terminals"
    aria-label="Troubleshoot" :aria-expanded="panel.open" @click="panel.open ? panel.hide() : panel.show()"
  >
    <AppIcon name="wrench" /><span class="txt">Troubleshoot</span>
  </button>
</template>

<style scoped>
@media (max-width: 1100px) { .txt { display: none; } }
</style>
