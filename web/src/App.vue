<script setup lang="ts">
import { computed, onMounted } from "vue";
import AppHeader from "@/components/header/AppHeader.vue";
import ConnectionBanner from "@/components/ConnectionBanner.vue";
import WorkArea from "@/components/WorkArea.vue";
import LobbyScreen from "@/components/screens/LobbyScreen.vue";
import CoverScreen from "@/components/screens/CoverScreen.vue";
import CompleteScreen from "@/components/screens/CompleteScreen.vue";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const lab = useLab();
const session = useSession();
const screen = computed(() => session.screen);
onMounted(session.start);
</script>

<template>
  <template v-if="lab.state">
    <AppHeader />
    <main>
      <!-- Always mounted: it holds the student's terminal session. -->
      <WorkArea :inert="!!screen" />
      <LobbyScreen v-if="screen?.name === 'lobby'" />
      <CoverScreen v-else-if="screen?.name === 'cover'" />
      <CompleteScreen v-else-if="screen?.name === 'complete'" :chapter="screen.chapter" :whole-track="screen.wholeTrack" />
    </main>
  </template>
  <ConnectionBanner />
</template>

<style scoped>
main { position: relative; min-height: 0; }
</style>
