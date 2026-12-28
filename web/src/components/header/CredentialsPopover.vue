<script setup lang="ts">
import { ref, useTemplateRef } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import CredentialList from "@/components/ui/CredentialList.vue";
import { useCredentials } from "@/composables/useCredentials";
import { useDismiss } from "@/composables/useDismiss";

const root = useTemplateRef<HTMLElement>("root");
const open = ref(false);
useDismiss(root, open);
const { credentials, failed, load } = useCredentials();

function toggle(): void {
  open.value = !open.value;
  if (open.value) void load();
}
</script>

<template>
  <div ref="root">
    <button id="credsBtn" class="barbtn" type="button" aria-haspopup="dialog" :aria-expanded="open" aria-controls="credsPop" @click="toggle">
      <AppIcon name="key" /><span>Credentials</span>
    </button>
    <div v-show="open" id="credsPop" role="dialog" aria-label="Lab credentials">
      <span v-if="failed">The credentials could not be loaded. Close this and try again.</span>
      <CredentialList v-else :credentials="credentials" />
    </div>
  </div>
</template>

<style scoped>
#credsPop { position: absolute; z-index: 8; right: 14px; top: 52px; width: min(380px, calc(100vw - 28px));
  background: var(--surface); color: var(--ink); border: 1px solid var(--line); border-radius: var(--r-md);
  box-shadow: var(--shadow); padding: 14px; display: grid; gap: 12px; }
</style>
