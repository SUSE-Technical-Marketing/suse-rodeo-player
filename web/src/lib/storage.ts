/**
 * Browser storage that keeps working when the browser blocks it or it is full:
 * a value that cannot be written is kept in memory for this visit.
 */
export class SafeStorage {
  private readonly memory = new Map<string, string>();

  constructor(private readonly backing: () => Storage) {}

  get(key: string): string | null {
    const kept = this.memory.get(key);
    if (kept !== undefined) return kept;
    try {
      return this.backing().getItem(key);
    } catch {
      return null;
    }
  }

  set(key: string, value: string | null): void {
    this.memory.delete(key);
    try {
      if (value === null) this.backing().removeItem(key);
      else this.backing().setItem(key, value);
    } catch {
      if (value !== null) this.memory.set(key, value);
    }
  }

  /** Forget every value whose name matches. */
  clear(names: RegExp): void {
    let stored: string[] = [];
    try {
      stored = Object.keys(this.backing());
    } catch { /* blocked: there is only the memory */ }
    for (const key of [...stored, ...this.memory.keys()]) if (names.test(key)) this.set(key, null);
  }

  /** null when missing or not a whole number, never 0 by accident. */
  integer(key: string): number | null {
    const raw = this.get(key);
    return raw !== null && /^\d+$/.test(raw) ? Number(raw) : null;
  }
}

export const storage = new SafeStorage(() => window.localStorage);
