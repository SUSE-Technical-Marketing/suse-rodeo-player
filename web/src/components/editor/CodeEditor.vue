<script setup lang="ts">
import { EditorView } from "@codemirror/view";
import { onBeforeUnmount, onMounted, useTemplateRef, watch } from "vue";
import { editorState } from "@/lib/codemirror";
import type { OpenFile } from "@/stores/workspace";

const props = defineProps<{ file: OpenFile }>();
const emit = defineEmits<{ edit: [text: () => string]; save: [] }>();
const host = useTemplateRef<HTMLElement>("host");
let view: EditorView | undefined;

const stateOf = (file: OpenFile) =>
  editorState({ ...file, onEdit: (text) => emit("edit", text), onSave: () => emit("save") });

onMounted(() => (view = new EditorView({ parent: host.value!, state: stateOf(props.file) })));
onBeforeUnmount(() => view?.destroy());

watch(() => props.file, (file, old) => {
  const again = file.path === old.path; // it changed on the machine: stay in the same place
  const at = again ? Math.min(view!.state.selection.main.head, file.text.length) : 0;
  const top = again ? view!.scrollDOM.scrollTop : 0;
  view!.setState(stateOf(file));
  view!.dispatch({ selection: { anchor: Math.min(at, view!.state.doc.length) } });
  requestAnimationFrame(() => view && (view.scrollDOM.scrollTop = top));
});
</script>

<template>
  <div ref="host" class="code" />
</template>

<style scoped>
.code { height: 100%; min-height: 0; overflow: hidden;
  --ed-keyword: light-dark(#8a3ffc, #c4a5ff); --ed-name: light-dark(#17734a, #90ebcd);
  --ed-string: light-dark(#0b5cad, #8ec5ff); --ed-value: light-dark(#b2440f, #ffa06e);
  --ed-function: light-dark(#7a5b00, #efd37a); --ed-comment: light-dark(#5f746d, #7f9c93);
  --ed-line: light-dark(rgba(12, 50, 44, .04), rgba(144, 235, 205, .05));
  --ed-selection: light-dark(#bfe8d3, #1d5a47); }
</style>
