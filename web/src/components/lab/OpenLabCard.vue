<script setup lang="ts">
import { computed } from "vue";
import { useLab } from "@/stores/lab";
import { usePreferences } from "@/stores/preferences";
import FloatingCard from "./FloatingCard.vue";

const lab = useLab();
const preferences = usePreferences();
const url = computed(() => lab.state!.guide_url);
</script>

<template>
  <FloatingCard
    tag="Your lab" small="Your lab" :name="url ? 'Workshop guide and credentials' : 'Credentials'"
    :excerpt="url ? 'Open the guide for the exercises. Your user names and passwords are there too.'
      : 'Open the guide panel for your user names and passwords.'"
  >
    <button type="button" class="btn outline" @click="preferences.foldGuide(false)">Credentials</button>
    <a v-if="url" class="btn primary" :href="url" target="_blank" rel="noopener noreferrer">Workshop guide</a>
  </FloatingCard>
</template>
