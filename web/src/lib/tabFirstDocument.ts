// Whether this document is the first the app has drawn in its browser tab:
// a link or an address opened in a new tab, not a reload or an address typed
// into a tab that showed the app before. The tab's own storage keeps the mark
// through both (Chrome copies it into a duplicated tab too). Read once, as the
// document starts (router.ts loads it then).
const TAB_SEEN_KEY = "leafen:tab-seen";

let first = false;
if (typeof window !== "undefined") {
  try {
    first = window.sessionStorage.getItem(TAB_SEEN_KEY) === null;
    window.sessionStorage.setItem(TAB_SEEN_KEY, "1");
  } catch {
    // Without the tab's storage no opening counts as the tab's first.
    first = false;
  }
}

/**
 * Whether the screen this document opened at is the first of the app in its
 * tab: an empty page shown so takes the caret at its title's end on a
 * pointer's screen, as one opened in the app does (emptyPageTitleCaret.ts).
 */
export function openedFirstInTab() {
  return first;
}
