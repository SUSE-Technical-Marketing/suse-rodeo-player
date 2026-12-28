import { defineStore } from "pinia";
import { shallowRef } from "vue";
import { api } from "@/api/client";
import type { Health } from "@/api/types";

/** Whether each part of the lab answers. The server probes and caches. */
export const useHealth = defineStore("health", () => {
  const health = shallowRef<Health | null>(null);

  async function check(): Promise<void> {
    try {
      health.value = await api.health();
    } catch {
      // Keep the last answer; the lab store reports a lost connection.
    }
  }

  return { health, check };
});
