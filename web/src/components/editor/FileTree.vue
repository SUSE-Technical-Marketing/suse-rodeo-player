<script setup lang="ts">
import { computed } from "vue";
import AppIcon from "@/components/ui/AppIcon.vue";
import { joinPath, type Workspace } from "@/stores/workspace";

const props = withDefaults(defineProps<{ workspace: Workspace; path?: string; depth?: number }>(), { path: "", depth: 0 });
defineOptions({ name: "FileTree" });

const folder = computed(() => props.workspace.folders.get(props.path));
const rows = computed(() => (folder.value?.entries ?? []).map((e) => ({ ...e, path: joinPath(props.path, e.name) })));
const isOpen = (path: string) => !!props.workspace.folders.get(path)?.open;
const indent = computed(() => ({ paddingLeft: `${8 + props.depth * 14}px` }));
</script>

<template>
  <ul v-if="folder?.open">
    <li v-for="row in rows" :key="row.path">
      <button
        v-if="row.dir" type="button" class="entry" :style="indent" :title="row.name" :aria-expanded="isOpen(row.path)"
        @click="workspace.toggle(row.path)"
      >
        <AppIcon name="down" class="chev" /><span>{{ row.name }}</span>
      </button>
      <button
        v-else type="button" class="entry" :style="indent" :title="row.name" :aria-current="row.path === workspace.selected.value || undefined"
        @click="workspace.open(row.path)"
      >
        <AppIcon name="file" /><span>{{ row.name }}</span>
      </button>
      <FileTree v-if="row.dir" :workspace="workspace" :path="row.path" :depth="depth + 1" />
    </li>
    <li v-if="folder.error" class="note bad" :style="indent">Cannot show this folder: {{ folder.error }}.</li>
    <li v-else-if="!folder.entries" class="note" :style="indent">Loading…</li>
    <li v-else-if="!rows.length" class="note" :style="indent">Empty</li>
    <li v-if="folder.truncated" class="note" :style="indent">Only the first {{ rows.length }} are shown.</li>
  </ul>
</template>

<style scoped>
ul { list-style: none; margin: 0; padding: 0; }
.entry { display: flex; align-items: center; gap: 6px; width: 100%; border: 0; background: transparent; cursor: pointer;
  padding: 3px 8px; font-size: 13px; text-align: left; color: var(--ink-2); }
.entry span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.entry:hover { background: var(--sunk); color: var(--ink); }
.entry[aria-current] { background: var(--go-soft); color: var(--ink); font-weight: 600; }
.entry .i { width: 14px; height: 14px; }
.chev { transform: rotate(-90deg); transition: transform .12s; }
[aria-expanded="true"] .chev { transform: none; }
.note { padding: 3px 8px; font-size: 12.5px; color: var(--ink-3); }
.note.bad { color: var(--warn); }
</style>
