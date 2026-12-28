<script setup lang="ts">
// An editor tab: the folder's tree, and the open file, which saves itself.
import { defineAsyncComponent, onBeforeUnmount, onMounted, watch } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { useEditors } from "@/stores/editors";
import type { OpenTab } from "@/stores/tabs";
import FileTree from "./FileTree.vue";
import SaveStatus from "./SaveStatus.vue";

const CodeEditor = defineAsyncComponent(() => import("./CodeEditor.vue"));

const props = defineProps<{ tab: OpenTab; active: boolean }>();
const workspace = useEditors().workspace(props.tab.url);
const { file, problem, save, selected } = workspace;

// The student works in the terminal too: save on the way out, look again on the way back.
watch(() => props.active, (active) => void (active ? workspace.refresh() : workspace.flush()), { immediate: true });
function onVisibility(): void {
  if (document.hidden) void workspace.flush();
  else if (props.active) void workspace.refresh();
}
onMounted(() => document.addEventListener("visibilitychange", onVisibility));
onBeforeUnmount(() => {
  document.removeEventListener("visibilitychange", onVisibility);
  void workspace.flush();
});
</script>

<template>
  <div class="editor" role="group" :aria-label="tab.title">
    <nav class="tree" aria-label="Files"><FileTree :workspace="workspace" /></nav>
    <div class="main">
      <div v-if="file" class="bar">
        <span class="path" :title="file.path">{{ file.path }}</span>
        <span v-if="!file.writable" class="tag">Read only</span>
        <SaveStatus v-else v-bind="save" />
      </div>
      <div v-if="save.state === 'conflict'" class="conflict" role="alert">
        <span><b>{{ selected }} changed on the machine</b> while you were editing it. Which one do you want to keep?</span>
        <button type="button" class="btn outline small" @click="workspace.useTheirs">Load the machine's</button>
        <button type="button" class="btn outline small" @click="workspace.keepMine">Keep mine</button>
      </div>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <CodeEditor v-if="file" :file="file" @edit="workspace.edit" @save="workspace.flush" />
      <p v-else-if="!problem" class="empty"><AppIcon name="file" /> Choose a file on the left. Changes are saved as you type.</p>
    </div>
  </div>
</template>

<style scoped>
.editor { position: absolute; inset: 0; display: grid; grid-template-columns: minmax(130px, 24%) minmax(0, 1fr);
  background: var(--surface); }
.tree { overflow: auto; padding: 8px 0; border-right: 1px solid var(--line); }
.main { display: flex; flex-direction: column; min-width: 0; min-height: 0; }
.main > .code { flex: 1; }
.bar { display: flex; align-items: center; gap: 12px; padding: 6px 14px; border-bottom: 1px solid var(--line); }
.path { font: 12.5px var(--mono); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; margin-right: auto; }
.conflict { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 10px 14px; font-size: 13.5px;
  background: var(--warn-soft); border-bottom: 1px solid var(--warn-line); }
.conflict span { flex: 1 1 260px; }
.problem { margin: 0; padding: 10px 14px; font-size: 13.5px; color: var(--warn); }
.empty { margin: auto; padding: 24px; color: var(--ink-2); font-size: 14px; text-align: center; }
.empty .i { vertical-align: -3px; }
</style>
