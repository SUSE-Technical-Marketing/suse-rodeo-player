import { defineStore } from "pinia";
import { computed, ref } from "vue";
import { storage } from "@/lib/storage";

export const THEMES = ["auto", "light", "dark"] as const;
export type Theme = (typeof THEMES)[number];

export const MIN_GUIDE_WIDTH = 340;

/** How this viewer likes the page. Kept in the browser. */
export const usePreferences = defineStore("preferences", () => {
  const saved = storage.get("rodeo-theme");
  const theme = ref<Theme>(THEMES.find((t) => t === saved) ?? "auto");
  const systemDark = matchMedia("(prefers-color-scheme: dark)");
  const systemIsDark = ref(systemDark.matches);
  systemDark.addEventListener("change", (e) => (systemIsDark.value = e.matches));
  const dark = computed(() => (theme.value === "auto" ? systemIsDark.value : theme.value === "dark"));

  function nextTheme(): void {
    theme.value = THEMES[(THEMES.indexOf(theme.value) + 1) % THEMES.length]!;
    storage.set("rodeo-theme", theme.value === "auto" ? null : theme.value);
    if (theme.value === "auto") delete document.documentElement.dataset["theme"];
    else document.documentElement.dataset["theme"] = theme.value;
  }

  /** Of the track's texts; null: what the browser asks for. */
  const language = ref(storage.get("rodeo-language"));
  function setLanguage(code: string): void {
    language.value = code;
    storage.set("rodeo-language", code);
  }

  const guideFolded = ref(storage.get("rodeo-guide") === "folded");
  function foldGuide(folded: boolean): void {
    guideFolded.value = folded;
    storage.set("rodeo-guide", folded ? "folded" : null);
  }

  /** null: the default width from the stylesheet. */
  const guideWidth = ref(storage.integer("rodeo-guide-w"));
  function resizeGuide(width: number | null): void {
    guideWidth.value = width === null ? null : Math.max(MIN_GUIDE_WIDTH, Math.round(width));
    storage.set("rodeo-guide-w", guideWidth.value === null ? null : String(guideWidth.value));
  }

  const smallCard = ref(storage.get("rodeo-float") === "mini");
  function shrinkCard(small: boolean): void {
    smallCard.value = small;
    storage.set("rodeo-float", small ? "mini" : null);
  }

  return { theme, dark, nextTheme, language, setLanguage, guideFolded, foldGuide, guideWidth, resizeGuide, smallCard, shrinkCard };
});
