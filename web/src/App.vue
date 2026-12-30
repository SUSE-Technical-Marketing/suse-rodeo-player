<script setup lang="ts">
import { computed, onMounted, ref, watchEffect } from "vue";
import AppHeader from "@/components/header/AppHeader.vue";
import ConnectionBanner from "@/components/ConnectionBanner.vue";
import WorkArea from "@/components/WorkArea.vue";
import LobbyScreen from "@/components/screens/LobbyScreen.vue";
import CoverScreen from "@/components/screens/CoverScreen.vue";
import CompleteScreen from "@/components/screens/CompleteScreen.vue";
import TroubleshootPanel from "@/components/troubleshoot/TroubleshootPanel.vue";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";
import { useTroubleshoot } from "@/stores/troubleshoot";

const lab = useLab();
const session = useSession();
const troubleshoot = useTroubleshoot();
const screen = computed(() => session.screen);

/** Not before the first setup: a product opened sooner would show how it was then. */
const working = ref(false);
watchEffect(() => {
  const s = lab.state;
  if (s?.prepared && (!s.chapters.length || s.entered || s.completed.length)) working.value = true;
});
onMounted(session.start);
</script>

<template>
  <template v-if="lab.state">
    <AppHeader />
    <main>
      <!-- Mounted for good: it holds the student's terminal session. -->
      <WorkArea v-if="working" :inert="!!screen || troubleshoot.open" />
      <LobbyScreen v-if="screen?.name === 'lobby'" />
      <CoverScreen v-else-if="screen?.name === 'cover'" />
      <CompleteScreen v-else-if="screen?.name === 'complete'" :chapter="screen.chapter" :whole-track="screen.wholeTrack" />
      <TroubleshootPanel v-if="lab.state.troubleshoot && troubleshoot.opened" v-show="troubleshoot.open" />
    </main>
  </template>
  <ConnectionBanner />
</template>

<style scoped>
main { position: relative; min-height: 0; }
</style>
