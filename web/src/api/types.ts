// What the player answers. Keep in step with internal/server/player.go, health.go
// and internal/track/outline.go.

export type Action = "enter" | "check" | "next" | "skip";
export type ScriptKind = "setup" | "check" | "solve" | "cleanup";

export interface LabTab {
  index: number;
  title: string;
  type: string;
  /** Empty when this lab has no address for the tab. */
  url: string;
  /** The page does not work inside this one. */
  new_window?: boolean;
}

export interface ChapterSummary {
  index: number;
  title: string;
  name: string;
  number: number | null;
  difficulty: string;
  /** Whether the chapter has a check script. */
  check: boolean;
}

export interface ScriptResult {
  kind: ScriptKind;
  /** The machine it ran on; "" for the lab host. */
  machine: string;
  exit: number;
  timed_out: boolean;
  seconds: number;
  /** Only a check's output reaches the page. */
  output?: string;
}

export interface MoveResult {
  action: Action;
  ok: boolean;
  message: string;
  scripts: ScriptResult[];
  finished: number;
}

export interface LabState {
  /** Another one after a reset or with another track, at the same address. */
  lab: string;
  title: string;
  chapters: ChapterSummary[];
  current: number;
  entered: boolean;
  completed: number[];
  skipped: number[];
  /** Highest chapter the student may read. */
  readable: number;
  busy: Action | null;
  busy_seconds: number;
  busy_script: { chapter: number; kind: ScriptKind } | null;
  last: MoveResult | null;
  tabs: LabTab[];
  guide_url: string;
  credentials: boolean;
}

export type SectionKind = "cover" | "credentials" | "task" | "optional" | "why" | "more" | "section";

export interface Section {
  kind: SectionKind;
  title: string;
  name: string;
  number: number | null;
  markdown: string;
}

export interface Step {
  kind: "task" | "optional";
  name: string;
  number: number | null;
  /** Indexes into the chapter's sections. */
  sections: number[];
}

export interface ChapterView extends ChapterSummary {
  teaser: string;
  tabs: LabTab[];
  sections: Section[];
  steps: Step[];
}

export interface HealthItem {
  name: string;
  /** null: this part is not probed. */
  ok: boolean | null;
}

export interface Health {
  checked: boolean;
  ready: boolean;
  items: HealthItem[];
}

export interface Credential {
  label: string;
  user: string;
  password: string;
}
