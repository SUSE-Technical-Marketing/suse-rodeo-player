import type { LabTab } from "@/api/types";

/**
 * Which tab to show when the list of tabs changes, as it does with the chapter:
 * the one that was open, wherever it is now, and otherwise the first, which is
 * where a chapter means to start.
 */
export function tabToShow(tabs: readonly LabTab[], open: LabTab | undefined): number {
  if (!open) return 0;
  const same = tabs.findIndex((t) => t.url === open.url && t.title === open.title);
  const here = same >= 0 || !open.url ? same : tabs.findIndex((t) => t.url === open.url);
  return Math.max(0, here);
}
