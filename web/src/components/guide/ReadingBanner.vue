<script setup lang="ts">
import { computed } from "vue";
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const guide = useGuide();
const lab = useLab();
const session = useSession();
const current = computed(() => lab.state!.current);
</script>

<template>
  <div id="reading">
    <span>You are reading chapter {{ guide.chapter!.index + 1 }}. Your lab is on chapter {{ current + 1 }}.</span>
    <button type="button" class="btn outline small" @click="session.goTo(current)">Back to chapter {{ current + 1 }}</button>
  </div>
</template>

<style scoped>
#reading { display: flex; align-items: center; gap: 10px; padding: 8px 20px; font-size: 13px; background: var(--sunk);
  border-bottom: 1px solid var(--line); color: var(--ink-2); }
#reading button { margin-left: auto; flex: none; }
</style>
