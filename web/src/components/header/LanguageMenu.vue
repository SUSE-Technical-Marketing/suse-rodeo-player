<script setup lang="ts">
// The language of the track's texts. The page's own words stay as they are.
import { computed, nextTick, ref, useTemplateRef } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { useDismiss } from "@/composables/useDismiss";
import { languageName } from "@/lib/language";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const lab = useLab();
const session = useSession();

const root = useTemplateRef<HTMLElement>("root");
const open = ref(false);
useDismiss(root, open);

const current = computed(() => lab.state!.language);
const label = computed(() => `Language of the guide: ${languageName(current.value)}`);

async function toggle(): Promise<void> {
  open.value = !open.value;
  if (!open.value) return;
  await nextTick();
  root.value?.querySelector<HTMLElement>("li [aria-current]")?.focus();
}
function pick(code: string): void {
  open.value = false;
  root.value?.querySelector<HTMLElement>("#languageBtn")?.focus();
  session.setLanguage(code);
}
</script>

<template>
  <div ref="root">
    <button
      id="languageBtn" class="barbtn icon" type="button" :title="label" :aria-label="label" :aria-expanded="open"
      aria-controls="languageMenu" @click="toggle"
    >
      <AppIcon name="globe" />
    </button>
    <ul v-show="open" id="languageMenu" aria-label="Language of the guide">
      <li v-for="code in lab.state!.languages" :key="code">
        <button type="button" :lang="code" :aria-current="code === current || undefined" @click="pick(code)">
          <span>{{ languageName(code) }}</span>
          <AppIcon v-if="code === current" name="check" />
        </button>
      </li>
    </ul>
  </div>
</template>

<style scoped>
#languageMenu { position: absolute; z-index: 8; right: 14px; top: 52px; min-width: 210px;
  background: var(--surface); color: var(--ink); border: 1px solid var(--line); border-radius: var(--r-md);
  box-shadow: var(--shadow); padding: 6px; margin: 0; list-style: none; max-height: 70vh; overflow: auto; }
#languageMenu button { width: 100%; display: flex; align-items: center; justify-content: space-between; gap: 12px;
  text-align: left; border: 0; background: transparent; padding: 8px 10px; border-radius: var(--r-sm); cursor: pointer;
  font-size: 14px; }
#languageMenu button:hover { background: var(--sunk); }
#languageMenu button[aria-current] { background: var(--go-soft); }
</style>
