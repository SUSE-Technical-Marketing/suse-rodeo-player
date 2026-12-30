<script setup lang="ts">
// The first visit: the lab's setup and every part of it as it comes up, and what lies ahead.
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import type { HealthItem, Setup } from "@/api/types";
import TroubleshootButton from "@/components/troubleshoot/TroubleshootButton.vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import StatusCard from "@/components/ui/StatusCard.vue";
import { chapterName, moveFailure, plural } from "@/lib/chapters";
import { useHealth } from "@/stores/health";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const POLL_MS = 3_000;
/** Then "Continue anyway": a slow probe never locks anyone out. Only the lab's own setup does. */
const PATIENCE_MS = 90_000;

const lab = useLab();
const session = useSession();
const store = useHealth();
const late = ref(false);

const state = computed(() => lab.state!);
const ahead = computed(() => (lab.hasTrack ? state.value.chapters.map(chapterName) : state.value.tabs.map((t) => t.title)));
const healthy = computed(() => !!store.health && (store.health.ready || !store.health.checked));
const ready = computed(() => state.value.prepared && healthy.value);
const failed = computed(() => !state.value.prepared && !lab.busy && state.value.machines.some((m) => m.setup === "failed"));
const why = computed(() => session.error || moveFailure(state.value) || "It failed, or was stopped before it was done.");
const title = computed(() => {
  if (failed.value) return "Your lab is not ready";
  return ready.value ? "Your lab is ready" : "Your lab is getting ready";
});
const share = computed(() => {
  const up = [
    ...state.value.machines.map((m) => m.setup === "done"),
    ...(store.health?.items ?? []).filter((i) => i.ok !== null).map((i) => i.ok),
  ];
  return up.length ? Math.round((100 * up.filter(Boolean).length) / up.length) : 100;
});
const know = computed(() => {
  if (lab.hasTrack) return "Every chapter's story is one click away, and a check tells you what is still missing.";
  return state.value.guide_url
    ? "The workshop guide opens from the guide panel, next to your credentials."
    : "Your credentials are in the guide panel and under Credentials at the top.";
});

const SETUP: Record<Setup, { kind: string; text: string }> = {
  waiting: { kind: "", text: "Waiting" },
  running: { kind: "wait", text: "Setting up" },
  done: { kind: "ok", text: "Ready" },
  failed: { kind: "bad", text: "Failed" },
};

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
});
watch(() => state.value.prepared, (prepared) => {
  if (prepared) patience = setTimeout(() => (late.value = true), PATIENCE_MS);
}, { immediate: true });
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
        <h2 id="lobbyTitle">{{ title }}</h2>
        <p class="lead">This lab is yours alone: nobody else works on it, so you can try things and break things.</p>
        <div id="lobbyRows" aria-live="polite">
          <div v-for="m in state.machines" :key="`setup ${m.name}`" class="lrow" :class="SETUP[m.setup].kind">
            <span class="ic"><AppIcon v-if="m.setup === 'done'" name="check" /></span>
            <span class="name">Setup of {{ m.name }}</span>
            <span class="st">{{ SETUP[m.setup].text }}</span>
          </div>
          <div v-for="item in store.health?.items" :key="item.name" class="lrow" :class="row(item).kind">
            <span class="ic"><AppIcon v-if="item.ok" name="check" /></span>
            <span class="name">{{ item.name }}</span>
            <span class="st">{{ row(item).text }}</span>
          </div>
          <div v-if="store.health?.checked || state.machines.length" id="lobbyBar"><span :style="{ width: `${share}%` }" /></div>
        </div>
        <StatusCard v-if="failed" class="problem" kind="bad" title="The setup of this lab failed" :detail="why" />
        <div class="go">
          <button id="lobbyGo" type="button" class="btn primary" :disabled="!ready" @click="session.leaveLobby">Enter lab</button>
          <button v-if="failed" type="button" class="btn outline" @click="session.run('prepare')">Try the setup again</button>
          <span v-else-if="!ready" class="note">
            {{ state.prepared ? "The button turns on when every part of the lab answers." : "The button turns on when the setup is done. That can take several minutes." }}
          </span>
          <button v-if="late && state.prepared && !ready" type="button" class="linkbtn" @click="session.leaveLobby">Continue anyway</button>
          <TroubleshootButton />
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
#lobby .problem { max-width: 600px; }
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
