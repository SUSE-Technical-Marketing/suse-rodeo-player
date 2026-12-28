<script setup lang="ts">
import { useLab } from "@/stores/lab";

const lab = useLab();
</script>

<template>
  <div id="connection" role="alert">
    <p v-if="lab.connection === 'expired'">
      <b>Your sign-in has ended.</b> Open your lab link again to go on. Your progress is kept on the lab.
    </p>
    <p v-else-if="lab.connection === 'lost'">
      <span class="spin" /> <b>Cannot reach your lab.</b> Trying again…
    </p>
  </div>
</template>

<style scoped>
#connection { position: fixed; z-index: 9; left: 50%; top: 68px; transform: translateX(-50%); }
p { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin: 0; padding: 10px 16px; font-size: 14px;
  max-width: calc(100vw - 32px); background: var(--warn-soft); color: var(--ink); border: 1px solid var(--warn-line);
  border-radius: var(--r-md); box-shadow: var(--shadow); }
</style>
