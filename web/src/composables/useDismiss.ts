import { onBeforeUnmount, onMounted, type Ref } from "vue";

/** Close a popover on Escape (focus goes back to its button) or on a click outside `root`. */
export function useDismiss(root: Readonly<Ref<HTMLElement | null>>, open: Ref<boolean>): void {
  function onKey(e: KeyboardEvent): void {
    if (e.key !== "Escape" || !open.value) return;
    open.value = false;
    root.value?.querySelector<HTMLElement>("[aria-expanded]")?.focus();
  }
  function onClick(e: MouseEvent): void {
    if (open.value && !e.composedPath().includes(root.value!)) open.value = false;
  }
  // A click into a lab tab never reaches this page; the window losing focus does.
  function onBlur(): void {
    if (document.activeElement instanceof HTMLIFrameElement) open.value = false;
  }
  onMounted(() => {
    document.addEventListener("keydown", onKey);
    document.addEventListener("click", onClick);
    window.addEventListener("blur", onBlur);
  });
  onBeforeUnmount(() => {
    document.removeEventListener("keydown", onKey);
    document.removeEventListener("click", onClick);
    window.removeEventListener("blur", onBlur);
  });
}
