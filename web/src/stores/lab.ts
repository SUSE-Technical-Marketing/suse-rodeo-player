import { defineStore } from "pinia";
import { computed, ref, shallowRef } from "vue";
import { api, ApiError } from "@/api/client";
import type { Credential, LabState } from "@/api/types";
import * as chapters from "@/lib/chapters";
import { usePreferences } from "./preferences";

/** `expired`: the lab login ran out, only the lab link helps. */
export type Connection = "ok" | "lost" | "expired";

/** The lab as the server last described it. Read only for components. */
export const useLab = defineStore("lab", () => {
  const preferences = usePreferences();
  const state = shallowRef<LabState | null>(null);
  const connection = ref<Connection>("ok");
  let misses = 0;

  const hasTrack = computed(() => !!state.value?.chapters.length);
  const busy = computed(() => !!state.value?.busy);
  const busyLabel = computed(() => (state.value?.busy ? `${chapters.busyLabel(state.value)}, ${state.value.busy_seconds} s` : ""));
  const primary = computed(() => (state.value ? chapters.primaryAction(state.value) : null));

  /** Keeps `connection` up to date for every request that goes through it. */
  async function track<T>(request: Promise<T>): Promise<T> {
    try {
      const answer = await request;
      misses = 0;
      connection.value = "ok";
      return answer;
    } catch (e) {
      if (!(e instanceof ApiError)) {
        misses += 1; // one dropped request is no news
        if (misses > 1 || !state.value) connection.value = "lost";
      } else {
        misses = 0;
        connection.value = e.status === 401 ? "expired" : "ok";
      }
      throw e;
    }
  }

  /** Fetch the state; the caller stores it with `accept` once it has dealt with the change. */
  const fetchState = () => track(api.state(preferences.language));
  const fetchChapter = (index: number) => track(api.chapter(index, preferences.language));
  function accept(next: LabState): void {
    state.value = next;
  }

  /** Asked for each time: a chapter's scripts can add some. */
  const loadCredentials = (): Promise<Credential[]> => track(api.credentials());

  return { state, connection, hasTrack, busy, busyLabel, primary, track, fetchState, fetchChapter, accept, loadCredentials };
});
