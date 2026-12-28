<script setup lang="ts">
// The first visit: every part of the lab as it comes up, and what lies ahead.
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import type { HealthItem } from "@/api/types";
import AppIcon from "@/components/ui/AppIcon.vue";
import { chapterName, plural } from "@/lib/chapters";
import { useHealth } from "@/stores/health";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const POLL_MS = 3_000;
/** Then "Continue anyway": a slow probe never locks anyone out. */
const PATIENCE_MS = 90_000;

const lab = useLab();
const session = useSession();
const store = useHealth();
const late = ref(false);

const state = computed(() => lab.state!);
const ahead = computed(() => (lab.hasTrack ? state.value.chapters.map(chapterName) : state.value.tabs.map((t) => t.title)));
const ready = computed(() => !!store.health && (store.health.ready || !store.health.checked));
const share = computed(() => {
  const probed = (store.health?.items ?? []).filter((i) => i.ok !== null);
  return probed.length ? Math.round((100 * probed.filter((i) => i.ok).length) / probed.length) : 100;
});
const know = computed(() => {
  if (lab.hasTrack) return "Every chapter's story is one click away, and a check tells you what is still missing.";
  return state.value.guide_url
    ? "The workshop guide opens from the guide panel, next to your credentials."
    : "Your credentials are in the guide panel and under Credentials at the top.";
});

function row(item: HealthItem): { kind: string; text: string } {
  if (item.ok === null) return { kind: "", text: "Not checked" };
  if (item.ok) return { kind: "ok", text: "Ready" };
  return late.value ? { kind: "bad", text: "Not answering yet" } : { kind: "wait", text: "Starting" };
}

let poll: ReturnType<typeof setInterval> | undefined;
let patience: ReturnType<typeof setTimeout> | undefined;
onMounted(() => {
  void store.check();
  poll = setInterval(() => void store.check(), POLL_MS);
  patience = setTimeout(() => (late.value = true), PATIENCE_MS);
});
onBeforeUnmount(() => {
  clearInterval(poll);
  clearTimeout(patience);
});
</script>

<template>
  <section id="lobby" class="view" aria-labelledby="lobbyTitle">
    <div class="wrap">
      <div class="left">
        <span class="eyebrow">{{ state.title }}</span>
        <h2 id="lobbyTitle">{{ ready ? "Your lab is ready" : "Your lab is getting ready" }}</h2>
        <p class="lead">This lab is yours alone: nobody else works on it, so you can try things and break things.</p>
        <div id="lobbyRows" aria-live="polite">
          <div v-for="item in store.health?.items" :key="item.name" class="lrow" :class="row(item).kind">
            <span class="ic"><AppIcon v-if="item.ok" name="check" /></span>
            <span class="name">{{ item.name }}</span>
            <span class="st">{{ row(item).text }}</span>
          </div>
          <div v-if="store.health?.checked" id="lobbyBar"><span :style="{ width: `${share}%` }" /></div>
        </div>
        <div class="go">
          <button id="lobbyGo" type="button" class="btn primary" :disabled="!ready" @click="session.leaveLobby">Enter lab</button>
          <span v-if="!ready" class="note">The button turns on when every part of the lab answers.</span>
          <button v-if="late && !ready" type="button" class="linkbtn" @click="session.leaveLobby">Continue anyway</button>
        </div>
      </div>
      <aside>
        <div class="plan">
          <span class="eyebrow">What you will do</span>
          <span class="big">{{ lab.hasTrack ? plural(ahead.length, "chapter") : "Your lab" }}</span>
          <ol><li v-for="(name, i) in ahead" :key="i">{{ name }}</li></ol>
        </div>
        <div class="know">
          <b>Good to know</b>
          <span>Your progress is kept on the lab. You can close this tab and come back with your lab link.</span>
          <span>{{ know }}</span>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
#lobby { background: var(--page); }
#lobby .wrap { display: flex; gap: 32px; flex-wrap: wrap; padding: 56px clamp(24px, 6vw, 72px); max-width: 1320px; margin: 0 auto; }
#lobby .left { flex: 1 1 560px; display: flex; flex-direction: column; gap: 22px; min-width: 0; }
#lobby .eyebrow { font-size: 13px; letter-spacing: .08em; text-transform: uppercase; color: var(--link); font-weight: 650; }
#lobby h2 { margin: 0; font-size: 44px; line-height: 1.1; font-weight: 700; }
#lobby .lead { margin: 0; font-size: 18px; line-height: 1.5; color: var(--ink-2); max-width: 560px; }
#lobbyRows { background: var(--surface); border: 1px solid var(--line); border-radius: var(--r-lg); padding: 22px 24px;
  display: flex; flex-direction: column; gap: 14px; max-width: 600px; }
.lrow { display: flex; align-items: center; gap: 14px; font-size: 16px; }
.lrow .ic { width: 28px; height: 28px; flex: none; border-radius: 14px; display: grid; place-items: center;
  border: 2px solid var(--line-2); }
.lrow.ok .ic { background: var(--go); border-color: var(--go); color: var(--go-ink); }
.lrow.ok .ic svg.i { stroke-width: 2.8; }
.lrow.wait .ic { border-color: var(--go); border-right-color: var(--line-2); animation: spin 1s linear infinite; }
.lrow.bad .ic { border-color: var(--warn-fill); }
.lrow .name { flex: 1; }
.lrow .st { font-size: 14px; color: var(--ink-2); }
.lrow.ok .st { color: var(--link); }
.lrow.bad .st { color: var(--warn); }
#lobbyBar { height: 6px; border-radius: 3px; background: var(--line); overflow: hidden; }
#lobbyBar span { display: block; height: 6px; background: var(--go); transition: width .4s; }
#lobby .go { display: flex; align-items: center; gap: 16px; flex-wrap: wrap; }
#lobby .go .btn.primary { min-height: 52px; font-size: 16px; }
#lobbyGo:disabled { background: var(--line-2); color: var(--ink-2); opacity: 1; }
#lobby .go .note { font-size: 14px; color: var(--ink-2); }
#lobby .linkbtn { background: none; border: 0; color: var(--link); text-decoration: underline; text-underline-offset: 3px;
  cursor: pointer; font-size: 14px; padding: 8px 0; }
#lobby aside { flex: 0 1 420px; display: flex; flex-direction: column; gap: 16px; }
#lobby .plan { background: var(--bar); color: var(--bar-ink); border-radius: var(--r-lg); padding: 24px;
  display: flex; flex-direction: column; gap: 12px; }
#lobby .plan .eyebrow { color: var(--bar-accent); }
#lobby .plan .big { font-size: 22px; font-weight: 650; }
#lobby .plan ol { margin: 0; padding-left: 20px; display: flex; flex-direction: column; gap: 6px; color: #e2efea; }
#lobby .know { background: var(--surface); border: 1px solid var(--line); border-radius: var(--r-lg); padding: 20px;
  font-size: 14px; line-height: 1.55; color: var(--ink-2); display: flex; flex-direction: column; gap: 8px; }
#lobby .know b { color: var(--ink); }
</style>
