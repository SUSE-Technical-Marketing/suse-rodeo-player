<script setup lang="ts">
import type { ChapterSummary } from "@/api/types";
import { chapterName, chapterStatus, STATUS_HINT } from "@/lib/chapters";
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const lab = useLab();
const guide = useGuide();
const session = useSession();

const status = (c: ChapterSummary) => chapterStatus(lab.state!, c.index);
const label = (c: ChapterSummary) => `Chapter ${c.index + 1}: ${chapterName(c)}, ${STATUS_HINT[status(c)]}`;
</script>

<template>
  <nav id="segments" aria-label="Chapters" :class="{ busy: lab.busy }">
    <button
      v-for="c in lab.state!.chapters" :key="c.index" type="button"
      :class="[status(c), { viewing: c.index === guide.chapter?.index && !guide.readingCurrent }]"
      :title="label(c)" :aria-label="label(c)"
      :aria-current="c.index === guide.chapter?.index ? 'page' : undefined"
      @click="session.goTo(c.index)"
    />
  </nav>
</template>

<style scoped>
#segments { display: flex; gap: 4px; }
#segments button { width: 28px; height: 22px; padding: 0; border: 0; background: transparent; cursor: pointer;
  position: relative; }
#segments button::before { content: ""; position: absolute; left: 0; right: 0; top: 8px; height: 6px; border-radius: 3px;
  background: var(--seg-ahead); transition: top .15s, height .15s; }
#segments button:hover::before { top: 6px; height: 10px; }
#segments button.done::before { background: var(--seg-done); }
#segments button.current::before { background: var(--seg-now); }
#segments button.viewing::after { content: ""; position: absolute; left: 50%; bottom: -2px; width: 6px; height: 6px;
  margin-left: -3px; border-radius: 50%; background: var(--bar-ink); }
#segments.busy button.current::before {
  background: linear-gradient(90deg, var(--seg-ahead) 0%, var(--go) 40%, var(--seg-ahead) 80%) 0 0 / 250% 100%;
  animation: sweep 1.4s linear infinite; }
@keyframes sweep { from { background-position: 100% 0; } to { background-position: -150% 0; } }
@media (prefers-reduced-motion: reduce) {
  #segments.busy button.current::before { background: var(--go); }
}
</style>
