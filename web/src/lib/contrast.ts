// Tracks bring their own colours (brand accents, white-on-dark highlights).
// Text under 4.5:1 contrast is pulled toward the theme's ink until it reads.
type Rgb = [number, number, number];

const MIN_RATIO = 4.5;

export function parseColor(css: string): { rgb: Rgb; alpha: number } {
  const [r = 0, g = 0, b = 0, alpha = 1] = (css.match(/[\d.]+/g) ?? []).map(Number);
  return { rgb: [r, g, b], alpha };
}

function luminance(color: Rgb): number {
  const [r, g, b] = color.map((v) => {
    const c = v / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  }) as Rgb;
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrastRatio(a: Rgb, b: Rgb): number {
  const [x, y] = [luminance(a), luminance(b)];
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
}

export function mix(over: Rgb, under: Rgb, share: number): Rgb {
  return over.map((v, k) => v * share + under[k]! * (1 - share)) as Rgb;
}

/** The nearest readable colour on the way from `color` to `ink`, or null when it reads already. */
export function readable(color: Rgb, background: Rgb, ink: Rgb): Rgb | null {
  if (contrastRatio(color, background) >= MIN_RATIO) return null;
  for (const keep of [0.6, 0.4, 0.2]) {
    const candidate = mix(color, ink, keep).map(Math.round) as Rgb;
    if (contrastRatio(candidate, background) >= MIN_RATIO) return candidate;
  }
  return ink;
}

function backgroundBehind(node: Element): Rgb {
  const layers: { rgb: Rgb; alpha: number }[] = [];
  for (let n: Element | null = node; n; n = n.parentElement) {
    const layer = parseColor(getComputedStyle(n).backgroundColor);
    if (layer.alpha > 0) layers.push(layer);
    if (layer.alpha >= 0.99) break;
  }
  const page = parseColor(getComputedStyle(document.body).backgroundColor).rgb;
  return layers.reduceRight((under, { rgb, alpha }) => mix(rgb, under, alpha), page);
}

const hasOwnText = (n: Element) =>
  [...n.childNodes].some((c) => c.nodeType === Node.TEXT_NODE && c.textContent!.trim() !== "");

/** Safe to run again after a theme change: it first puts the track's colours back. */
export function fixContrast(box: HTMLElement): void {
  box.querySelectorAll<HTMLElement>("[data-fixed-color]").forEach((n) => {
    n.style.removeProperty("color");
    if (n.dataset["fixedColor"]) n.style.setProperty("color", n.dataset["fixedColor"]);
    delete n.dataset["fixedColor"];
  });
  const ink = parseColor(getComputedStyle(box).color).rgb;
  box.querySelectorAll<HTMLElement>("*").forEach((n) => {
    if (n.closest("pre, svg") || !hasOwnText(n)) return;
    const better = readable(parseColor(getComputedStyle(n).color).rgb, backgroundBehind(n), ink);
    if (!better) return;
    n.dataset["fixedColor"] = n.style.getPropertyValue("color");
    n.style.setProperty("color", `rgb(${better.join(",")})`, "important");
  });
}
