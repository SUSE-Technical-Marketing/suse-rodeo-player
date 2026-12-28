// What internal/files/http.go answers. An editor tab's `url` names its machine and folder.
import { request } from "./client";

export interface Entry {
  name: string;
  dir: boolean;
}

export interface Listing {
  entries: Entry[];
  /** The folder holds more than the server lists. */
  truncated: boolean;
}

export interface FileContent {
  text: string;
  /** Names exactly this content; a save tells which one it started from. */
  version: string;
  writable: boolean;
}

export interface FilesApi {
  list(path: string): Promise<Listing>;
  read(path: string): Promise<FileContent>;
  /** The new version. Status 409 when the file is no longer at `version`. */
  write(path: string, text: string, version: string): Promise<string>;
}

export function filesOf(tabUrl: string): FilesApi {
  const [base, folder] = tabUrl.split("?");
  const at = (what: string, path: string) => `${base}/${what}?${folder}&path=${encodeURIComponent(path)}`;
  const headers = { "X-Rodeo-Player": "1" };
  return {
    list: (path) => request<Listing>(at("list", path), { headers }),
    read: (path) => request<FileContent>(at("file", path), { headers }),
    write: async (path, text, version) =>
      (await request<{ version: string }>(at("file", path), {
        method: "PUT",
        headers: { ...headers, "Content-Type": "application/json" },
        body: JSON.stringify({ text, version }),
      })).version,
  };
}
