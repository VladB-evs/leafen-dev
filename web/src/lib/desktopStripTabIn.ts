import { getFocusableTreeWalker } from "@react-aria/focus";
import { focusAsByKeys } from "./lastPress";

/**
 * The keys coming into the page from the desktop app's tab strip by Tab past its last part, or by Shift+Tab past
 * its first (desktop/tab_strip_keys.js), as into Notion's page from its tab bar (its Windows app 7.44.1, by where
 * UI Automation put the focus): Tab lands on the top bar's first control, Shift+Tab on the sidebar's last, each with
 * the keyboard's ring. Where that part is not shown, the page's own first or last control in its Tab order.
 */
export function takeKeysFromStrip(backward: boolean): void {
  const part = document.querySelector(backward ? '[data-app-sidebar="true"]:not([inert])' : "[data-topbar-bar]");
  const target = edgeControl(part instanceof HTMLElement ? part : null, backward) ?? edgeControl(document.body, backward);
  if (target) focusAsByKeys(target, { preventScroll: true });
}

/** The first or the last control the Tab key reaches inside root. */
function edgeControl(root: HTMLElement | null, last: boolean): HTMLElement | null {
  if (!root) return null;
  const walker = getFocusableTreeWalker(root, { tabbable: true });
  let found: HTMLElement | null = null;
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!(node instanceof HTMLElement)) continue;
    found = node;
    if (!last) break;
  }
  return found;
}
