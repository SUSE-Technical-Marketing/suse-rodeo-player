<script setup lang="ts">
// The chapter's main action. Not shown on an earlier chapter: it would read as that one's.
import { useGuide } from "@/stores/guide";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const guide = useGuide();
const lab = useLab();
const session = useSession();

function press(): void {
  const action = lab.primary?.action;
  if (action) void session.run(action);
}
</script>

<template>
  <button
    v-if="lab.primary" v-show="guide.readingCurrent" type="button" class="btn primary"
    :class="{ done: !lab.primary.action }" :disabled="lab.busy || !lab.primary.action" @click="press"
  >
    <template v-if="lab.busy"><span class="spin" />{{ lab.busyLabel }}</template>
    <template v-else>{{ lab.primary.label }}</template>
  </button>
</template>
