import { copyText } from "@/lib/clipboard";
import { useTabs } from "@/stores/tabs";

const FEEDBACK_MS = 2_000;

/** Show a short answer on a button inside track content, then put its label back. */
function flash(button: HTMLElement, message: string): void {
  const label = button.querySelector<HTMLElement>(".label");
  button.classList.add("copied");
  if (label) {
    label.dataset["text"] ??= label.textContent ?? "";
    label.textContent = message;
  }
  setTimeout(() => {
    button.classList.remove("copied");
    if (label) label.textContent = label.dataset["text"] ?? "";
  }, FEEDBACK_MS);
}

function codeOf(button: HTMLElement): string {
  const pre = button.closest(".my-3")?.querySelector("pre");
  // Numbered lines are blocks: innerText would add a new line to the one they have.
  const text = pre?.querySelector(".code-line") ? pre.textContent : pre?.innerText;
  return text?.replace(/\n$/, "") ?? "";
}

/**
 * Clicks inside track content: copy, paste, variables and tab buttons. That
 * content is plain HTML, not components, so one listener handles them all.
 */
export function useContentActions() {
  const tabs = useTabs();

  async function copy(text: string, button: HTMLElement): Promise<void> {
    if (await copyText(text)) flash(button, "Copied");
  }

  async function paste(button: HTMLElement): Promise<void> {
    const code = codeOf(button);
    if (await tabs.pasteToTerminal(code)) flash(button, "Pasted, press Enter");
    else if (await copyText(code)) flash(button, "Copied, paste it");
  }

  function onClick(event: MouseEvent): void {
    const target = event.target as Element;
    const button = target.closest<HTMLElement>(".rodeo-tab-button, .copy, .paste, .rodeo-var");
    if (!button) return;
    if (button.matches(".rodeo-tab-button")) tabs.open(Number(button.dataset["tab"]));
    else if (button.matches(".copy")) void copy(codeOf(button), button);
    else if (button.matches(".paste")) void paste(button);
    else void copy(button.textContent ?? "", button);
  }

  return { onClick };
}
