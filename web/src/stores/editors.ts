import { defineStore } from "pinia";
import { filesOf } from "@/api/files";
import { createWorkspace, type Workspace } from "./workspace";

const FLUSH_MS = 5_000;

/** The editor tabs' workspaces, by tab address. They outlive the chapter that opened them. */
export const useEditors = defineStore("editors", () => {
  const all = new Map<string, Workspace>();

  function workspace(url: string): Workspace {
    let found = all.get(url);
    if (!found) all.set(url, (found = createWorkspace(filesOf(url))));
    return found;
  }

  /** Save everything now, but do not hold the student up for a machine that is away. */
  async function flush(): Promise<void> {
    const saved = Promise.all([...all.values()].map((w) => w.flush()));
    await Promise.race([saved, new Promise((r) => setTimeout(r, FLUSH_MS))]);
  }

  const dirty = () => [...all.values()].some((w) => w.dirty.value);

  return { workspace, flush, dirty };
});
