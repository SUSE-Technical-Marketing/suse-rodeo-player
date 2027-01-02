<script setup lang="ts">
import { computed } from "vue";
import { chapterName } from "@/lib/chapters";
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";
import ChapterMenu from "./ChapterMenu.vue";
import ChapterTrail from "./ChapterTrail.vue";
import CredentialsPopover from "./CredentialsPopover.vue";
import HealthIndicator from "./HealthIndicator.vue";
import LanguageMenu from "./LanguageMenu.vue";
import ThemeButton from "./ThemeButton.vue";
import TroubleshootButton from "./TroubleshootButton.vue";

const lab = useLab();
const guide = useGuide();
const session = useSession();
const heading = computed(() => {
  if (!lab.hasTrack) return "Your lab";
  return guide.chapter ? `${guide.chapter.index + 1} · ${chapterName(guide.chapter)}` : "";
});
</script>

<template>
  <header>
    <div id="brand">
      <span id="product">{{ lab.state!.title }}</span>
      <h1 id="chapterTitle" :lang="guide.chapter?.language">{{ heading }}</h1>
    </div>
    <div v-if="lab.hasTrack" id="trail">
      <ChapterTrail />
      <ChapterMenu />
    </div>
    <div class="spacer" />
    <span id="status" role="status" aria-live="polite">
      <template v-if="lab.busy"><span class="spin" />{{ lab.busyLabel }}</template>
    </span>
    <HealthIndicator v-show="session.screen?.name !== 'lobby'" />
    <TroubleshootButton />
    <CredentialsPopover v-if="lab.state!.credentials" />
    <LanguageMenu v-if="lab.state!.languages.length" />
    <ThemeButton />
  </header>
</template>

<style scoped>
header { display: flex; align-items: center; gap: 18px; padding: 0 14px 0 20px; background: var(--bar);
  color: var(--bar-ink); position: relative; z-index: 6; min-width: 0; }
#brand { display: flex; flex-direction: column; line-height: 1.15; min-width: 0; }
#product { font-size: 11px; letter-spacing: .08em; text-transform: uppercase; color: var(--bar-accent);
  white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
#chapterTitle { font-size: 16px; font-weight: 650; margin: 0; white-space: nowrap; overflow: hidden;
  text-overflow: ellipsis; }
#trail { display: flex; align-items: center; gap: 10px; flex: none; }
#status { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; color: var(--bar-ink-2);
  white-space: nowrap; }
#status .spin { border-color: var(--bar-line); border-top-color: var(--go); }
</style>
