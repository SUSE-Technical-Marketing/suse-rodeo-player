/** What a language calls itself: "Español" for es, "中文（台灣）" for zh-tw. */
export function languageName(code: string): string {
  try {
    const name = new Intl.DisplayNames([code], { type: "language" }).of(code) ?? code;
    return name[0]!.toLocaleUpperCase(code) + name.slice(1);
  } catch {
    return code; // the browser does not know it
  }
}
