import { defineStore } from "pinia";
import { ref } from "vue";

/** The panel for who finds out why a script fails. It stays once opened: it holds shells. */
export const useTroubleshoot = defineStore("troubleshoot", () => {
  const open = ref(false);
  const opened = ref(false);

  function show(): void {
    open.value = opened.value = true;
  }
  return { open, opened, show, hide: () => (open.value = false) };
});
