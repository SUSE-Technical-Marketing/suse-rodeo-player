import type { Action, ChapterView, Credential, Health, LabState, ScriptLog, Troubleshooting } from "./types";

const TIMEOUT_MS = 15_000;
/** The front door's answers when the player behind it is down or restarting. */
const GATEWAY_ERRORS = [502, 503, 504];

/** The player answered, with an error. Any other error means it could not be reached. `status` 401 means the lab login has expired. */
export class ApiError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
  }
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  // A request that hangs must not hold up the ones queued behind it.
  const res = await fetch(path, { ...init, signal: AbortSignal.timeout(TIMEOUT_MS) });
  if (res.ok) return (await res.json()) as T;
  if (GATEWAY_ERRORS.includes(res.status)) throw new Error(`the player is not answering (${res.status})`);
  const body = (await res.json().catch(() => ({}))) as { error?: string };
  // HTTP/2 has no status text, so never rely on it.
  throw new ApiError(res.status, body.error ?? `the lab answered with error ${res.status}`);
}

/** Without a language the player goes by what the browser asks for. */
const inLanguage = (path: string, language: string | null) => (language ? `${path}?language=${encodeURIComponent(language)}` : path);

export const api = {
  state: (language: string | null) => request<LabState>(inLanguage("/api/state", language)),
  chapter: (index: number, language: string | null) => request<ChapterView>(inLanguage(`/api/chapter/${index}`, language)),
  health: () => request<Health>("/api/health"),
  credentials: async () => (await request<{ credentials: Credential[] }>("/api/credentials")).credentials,
  troubleshooting: () => request<Troubleshooting>("/api/troubleshoot"),
  scriptLog: (id: string) => request<ScriptLog>(`/api/troubleshoot/log/${encodeURIComponent(id)}`),
  /** `chapter` is the one on screen: the server refuses the move if the lab has left it. */
  move: (action: Action, chapter: number, target?: number) =>
    request<{ started: Action }>(`/api/${action}`, {
      method: "POST",
      headers: { "X-Rodeo-Player": "1", "Content-Type": "application/json" },
      body: JSON.stringify({ chapter, target }),
    }),
};
