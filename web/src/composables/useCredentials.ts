import { ref, shallowRef } from "vue";
import type { Credential } from "@/api/types";
import { useLab } from "@/stores/lab";

/** What the student signs in to the lab's products with; fetched on demand. */
export function useCredentials() {
  const lab = useLab();
  const credentials = shallowRef<Credential[]>([]);
  const failed = ref(false);

  async function load(): Promise<void> {
    try {
      credentials.value = await lab.loadCredentials();
      failed.value = false;
    } catch {
      failed.value = true;
    }
  }
  return { credentials, failed, load };
}
