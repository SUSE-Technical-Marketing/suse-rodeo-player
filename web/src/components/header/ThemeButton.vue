<script setup lang="ts">
import { computed } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { usePreferences, type Theme } from "@/stores/preferences";

const LABEL: Record<Theme, string> = {
  auto: "Theme follows your system",
  light: "Light theme",
  dark: "Dark theme",
};
const preferences = usePreferences();
const label = computed(() => `${LABEL[preferences.theme]}. Click to change.`);
</script>

<template>
  <button id="theme" class="barbtn icon" type="button" :title="label" :aria-label="label" @click="preferences.nextTheme">
    <AppIcon :name="preferences.theme" />
  </button>
</template>
