<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { useDismiss } from "@/composables/useDismiss";
import { chapterName, chapterStatus, STATUS_HINT } from "@/lib/chapters";
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const lab = useLab();
const guide = useGuide();
const session = useSession();

const root = useTemplateRef<HTMLElement>("root");
const open = ref(false);
useDismiss(root, open);

const shown = computed(() => guide.chapter?.index ?? lab.state!.current);
const items = computed(() =>
  lab.state!.chapters.map((c) => ({ index: c.index, name: chapterName(c), status: chapterStatus(lab.state!, c.index) })),
);

async function toggle(): Promise<void> {
  open.value = !open.value;
  if (!open.value) return;
  await nextTick();
  root.value?.querySelector<HTMLElement>("li button.viewing")?.focus();
}
function pick(index: number): void {
  open.value = false;
  void session.goTo(index);
}
</script>

<template>
  <div ref="root">
    <button
      id="chapterMenuBtn" class="barbtn" type="button" :aria-expanded="open" aria-controls="chapterMenu" @click="toggle"
    >
      <span id="where">Chapter {{ shown + 1 }} of {{ items.length }}</span>
      <AppIcon name="down" />
      <span class="sr">Chapters</span>
    </button>
    <ol v-show="open" id="chapterMenu">
      <li v-for="c in items" :key="c.index">
        <button type="button" :class="[c.status, { viewing: c.index === shown }]" @click="pick(c.index)">
          <span class="n"><AppIcon v-if="c.status === 'done'" name="check" /><template v-else>{{ c.index + 1 }}</template></span>
          <span :lang="lab.state!.language">{{ c.name }}</span>
          <span class="hint">
            <template v-if="c.status === 'ahead'"><AppIcon name="lock" /><span class="sr">{{ STATUS_HINT.ahead }}</span></template>
            <template v-else>{{ STATUS_HINT[c.status] }}</template>
          </span>
        </button>
      </li>
    </ol>
  </div>
</template>

<style scoped>
#where { font-size: 13px; color: var(--bar-ink-2); white-space: nowrap; }
#chapterMenu { position: absolute; z-index: 8; left: 20px; top: 52px; width: min(400px, calc(100vw - 40px));
  background: var(--surface); color: var(--ink); border: 1px solid var(--line); border-radius: var(--r-md);
  box-shadow: var(--shadow); padding: 6px; margin: 0; list-style: none; max-height: 70vh; overflow: auto; }
#chapterMenu button { width: 100%; display: grid; grid-template-columns: 22px 1fr auto; align-items: center; gap: 8px;
  text-align: left; border: 0; background: transparent; padding: 8px 10px; border-radius: var(--r-sm); cursor: pointer;
  font-size: 14px; }
#chapterMenu button:hover { background: var(--sunk); }
#chapterMenu button.viewing { background: var(--go-soft); }
#chapterMenu .n { width: 22px; height: 22px; border-radius: 50%; display: grid; place-items: center; font-size: 12px;
  font-weight: 650; border: 1.5px solid var(--line-2); color: var(--ink-2); }
#chapterMenu .n svg.i { width: 12px; height: 12px; stroke-width: 2.6; }
#chapterMenu .done .n { background: var(--go); border-color: var(--go); color: var(--go-ink); }
#chapterMenu .current .n { border-color: var(--ink); color: var(--ink); }
#chapterMenu .ahead { color: var(--ink-2); }
#chapterMenu .hint { display: inline-flex; font-size: 12px; color: var(--ink-3); white-space: nowrap; }
#chapterMenu .hint svg.i { width: 14px; height: 14px; }
@media (max-width: 1100px) { #where { display: none; } }
</style>
