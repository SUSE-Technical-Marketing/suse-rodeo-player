<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { useLab } from "@/stores/lab";
import { useSession } from "@/stores/session";

const props = defineProps<{ target: number }>();
const lab = useLab();
const session = useSession();
const yes = useTemplateRef<HTMLButtonElement>("yes");

const current = computed(() => lab.state!.current);
const one = computed(() => props.target === current.value + 1);
onMounted(() => yes.value?.focus());
</script>

<template>
  <div id="confirm" class="card ask" role="group" aria-labelledby="confirmTitle">
    <span class="ic"><AppIcon name="skipped" /></span>
    <span id="confirmTitle" class="t">{{ one ? `Skip chapter ${current + 1}?` : `Skip to chapter ${target + 1}?` }}</span>
    <span v-if="one" class="d">
      Its solution script runs first, so your lab ends up as if you had done it. Then chapter {{ target + 1 }} opens.
      This can take a few minutes.
    </span>
    <span v-else class="d">
      Every chapter before it is set up and solved first, in order, so your lab ends up as if you had done them.
      This can take several minutes.
    </span>
    <div class="row">
      <button ref="yes" type="button" class="btn outline small" @click="session.answerSkip(true)">Skip ahead</button>
      <button type="button" class="btn quiet small" @click="session.answerSkip(false)">Cancel</button>
    </div>
  </div>
</template>
