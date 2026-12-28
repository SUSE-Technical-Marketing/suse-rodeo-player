<script setup lang="ts">
// The guide of a lab without a track: the web guide and the credentials.
import { onMounted } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import CredentialList from "@/components/ui/CredentialList.vue";
import { useCredentials } from "@/composables/useCredentials";
import { useLab } from "@/stores/lab";
import GuideHead from "./GuideHead.vue";

const lab = useLab();
const { credentials, failed, load } = useCredentials();
onMounted(load);
</script>

<template>
  <GuideHead meta="Your lab" />
  <div class="body">
    <div v-if="lab.state!.guide_url" class="fcard">
      <h3>Workshop guide</h3>
      <p>The exercises for this lab are in the workshop guide. It opens in a new browser tab.</p>
      <a class="btn primary" :href="lab.state!.guide_url" target="_blank" rel="noopener noreferrer">
        <AppIcon name="guide" /><span>Open the workshop guide</span>
      </a>
    </div>
    <div v-if="credentials.length || failed" class="fcard">
      <h3>Sign in</h3>
      <p v-if="failed">The credentials could not be loaded. <button type="button" class="btn quiet small" @click="load">Try again</button></p>
      <CredentialList v-else :credentials="credentials" />
    </div>
    <div v-if="!lab.state!.guide_url" class="fcard">
      <h3>No step-by-step guide here</h3>
      <p>Use the tabs to reach each part of the lab and the terminal for the command line.</p>
    </div>
  </div>
</template>

<style scoped>
.body { flex: 1; min-height: 0; overflow: auto; padding: 20px; display: grid; gap: 14px; align-content: start; }
.fcard { border: 1px solid var(--line); border-radius: var(--r-md); padding: 14px; display: grid; gap: 10px; background: var(--surface); }
h3 { margin: 0; font-size: 15px; }
p { margin: 0; color: var(--ink-2); font-size: 14px; line-height: 1.5; }
</style>
