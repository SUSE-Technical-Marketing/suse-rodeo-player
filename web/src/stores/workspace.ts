import { computed, reactive, ref, shallowRef } from "vue";
import { ApiError } from "@/api/client";
import type { Entry, FilesApi } from "@/api/files";
import { Autosave, type SaveState } from "@/lib/autosave";

export interface Folder {
  open: boolean;
  /** null: not listed yet. */
  entries: Entry[] | null;
  truncated: boolean;
  error: string;
}

export interface OpenFile {
  path: string;
  text: string;
  writable: boolean;
}

const reason = (e: unknown) => (e instanceof ApiError ? e.message : "the lab did not answer");
export const joinPath = (folder: string, name: string) => (folder ? `${folder}/${name}` : name);

/** One editor tab: its tree, the open file and saving it. */
export function createWorkspace(api: FilesApi) {
  /** Every folder opened so far, by its path; "" is the top. */
  const folders = reactive(new Map<string, Folder>());
  /** A new object each time its text comes from the machine. */
  const file = shallowRef<OpenFile | null>(null);
  const selected = ref("");
  const problem = ref("");
  const save = ref<{ state: SaveState; problem: string }>({ state: "saved", problem: "" });
  const dirty = computed(() => save.value.state !== "saved");
  let autosave: Autosave | null = null;

  async function list(path: string): Promise<void> {
    const folder = folders.get(path)!;
    try {
      Object.assign(folder, await api.list(path), { error: "" });
    } catch (e) {
      folder.error = reason(e);
    }
  }

  async function toggle(path: string): Promise<void> {
    if (!folders.has(path)) folders.set(path, { open: false, entries: null, truncated: false, error: "" });
    const folder = folders.get(path)!;
    folder.open = !folder.open;
    if (folder.open) await list(path);
  }

  async function load(path: string): Promise<void> {
    const { text, version, writable } = await api.read(path);
    if (selected.value !== path) return; // the student has moved on
    autosave?.stop();
    save.value = { state: "saved", problem: "" };
    const mine = new Autosave({
      version,
      write: (t, v) => api.write(path, t, v),
      report: (state, why) => {
        if (autosave === mine) save.value = { state, problem: why };
      },
    });
    autosave = mine;
    file.value = { path, text, writable };
  }

  /** False when the file on screen has changes that could not be saved: they come first. */
  async function open(path: string): Promise<boolean> {
    await flush();
    if (dirty.value) return false;
    selected.value = path;
    problem.value = "";
    try {
      await load(path);
    } catch (e) {
      if (selected.value === path) {
        problem.value = `${path} cannot be opened: ${reason(e)}.`;
        file.value = null;
        autosave = null;
      }
    }
    return true;
  }

  const edit = (text: () => string) => autosave?.edit(text);
  const flush = (): Promise<void> => autosave?.flush() ?? Promise.resolve();

  /** Show what changed on the machine, without touching unsaved work. */
  async function refresh(): Promise<void> {
    if (!folders.has("")) return toggle("");
    await Promise.all([...folders].filter(([, f]) => f.open).map(([path]) => list(path)));
    const before = autosave;
    const current = file.value;
    if (!current || !before?.clean) return;
    try {
      const now = await api.read(current.path);
      const untouched = autosave === before && before.clean;
      if (untouched && now.version !== before.version) await load(current.path);
    } catch (e) {
      if (autosave === before) problem.value = `${current.path} cannot be read again: ${reason(e)}.`;
      return;
    }
    problem.value = "";
  }

  // -- after a conflict -----------------------------------------------------

  async function settle(choice: () => Promise<void>): Promise<void> {
    problem.value = "";
    try {
      await choice();
    } catch (e) {
      problem.value = `${selected.value}: ${reason(e)}.`;
    }
  }
  const keepMine = () => settle(async () => {
    const path = selected.value;
    await autosave!.overwrite((await api.read(path)).version);
  });
  const useTheirs = () => settle(() => load(selected.value));

  return { folders, file, selected, problem, save, dirty, toggle, open, edit, flush, refresh, keepMine, useTheirs };
}

export type Workspace = ReturnType<typeof createWorkspace>;
