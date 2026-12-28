<script setup lang="ts">
// The foot of the guide: what the last step did, and the action that moves on.
import { computed } from "vue";
import StatusCard from "@/components/ui/StatusCard.vue";
import { moveFailure } from "@/lib/chapters";
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";
import PrimaryButton from "./PrimaryButton.vue";
import SkipConfirm from "./SkipConfirm.vue";

const guide = useGuide();
const lab = useLab();
const session = useSession();

const failure = computed(() => (lab.state ? moveFailure(lab.state) : ""));
const canSkip = computed(() => {
  const state = lab.state!;
  return guide.readingCurrent && !lab.busy && !!lab.primary?.action && state.current < state.chapters.length - 1;
});
</script>

<template>
  <div id="actions">
    <div id="result" aria-live="polite">
      <StatusCard v-if="session.error" kind="bad" title="That did not work" :detail="session.error" />
      <StatusCard v-else-if="failure" kind="bad" title="That step did not finish" :detail="failure" />
      <StatusCard v-else-if="session.notice" kind="good" :title="session.notice.title" :detail="session.notice.detail" />
    </div>
    <SkipConfirm v-if="session.skipTarget !== null" :target="session.skipTarget" />
    <div class="row">
      <PrimaryButton id="primary" />
      <button v-if="canSkip" id="skip" type="button" class="btn quiet" @click="session.askSkip(lab.state!.current + 1)">Skip chapter</button>
    </div>
  </div>
</template>

<style scoped>
#actions { border-top: 1px solid var(--line); padding: 12px 18px 14px; display: grid; gap: 10px; background: var(--surface); }
#result:not(:has(.card)) { display: none; }
</style>
