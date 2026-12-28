<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from "vue";
import type { HealthItem } from "@/api/types";
import { useHealth } from "@/stores/health";
import { useLab } from "@/stores/lab";

const POLL_MS = 30_000;

const store = useHealth();
const lab = useLab();
const items = computed(() => store.health?.items ?? []);
const down = computed(() => items.value.filter((i) => i.ok === false));
const summary = computed(() =>
  down.value.length ? `${down.value.map((i) => i.name).join(", ")} not answering` : "Lab healthy",
);
const word = (i: HealthItem) => (i.ok === null ? "not checked" : i.ok ? "answering" : "not answering");
const details = computed(() => items.value.map((i) => `${i.name}: ${word(i)}`));

function check(): void {
  if (!document.hidden) void store.check();
}
let timer: ReturnType<typeof setInterval> | undefined;
onMounted(() => {
  check();
  timer = setInterval(check, POLL_MS);
  document.addEventListener("visibilitychange", check);
});
onBeforeUnmount(() => {
  clearInterval(timer);
  document.removeEventListener("visibilitychange", check);
});
</script>

<template>
  <button
    v-if="store.health?.checked && lab.connection === 'ok'" id="health" class="barbtn" type="button" :class="down.length ? 'warn' : 'ok'"
    :title="details.join('\n')" :aria-label="`Lab health. ${details.join('. ')}`" @click="store.check"
  >
    <span class="dot" /><span class="txt">{{ summary }}</span>
  </button>
</template>

<style scoped>
#health .dot { width: 8px; height: 8px; border-radius: 4px; background: var(--bar-ink-2); }
#health.ok .dot { background: var(--go); }
#health.warn .dot { background: var(--warn-fill); }
@media (max-width: 1100px) { .txt { display: none; } }
</style>
