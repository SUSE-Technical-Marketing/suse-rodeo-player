<script setup lang="ts">
// Only there when the lab's configuration asks for it.
import { useLab } from "@/stores/lab";
import { useTroubleshoot } from "@/stores/troubleshoot";

const lab = useLab();
const troubleshoot = useTroubleshoot();
</script>

<template>
  <button v-if="lab.state!.troubleshoot" type="button" class="linkbtn" @click="troubleshoot.show">Troubleshoot</button>
</template>
