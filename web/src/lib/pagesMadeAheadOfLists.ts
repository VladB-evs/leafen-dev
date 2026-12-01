import type { Page } from "@/types";

/**
 * The pages made on this device that a page list read may not list yet. A
 * whole read of the list begun before the server made such a page is read
 * without it, and its answer, coming once the page's making was answered (no
 * longer kept for the server), took the page out of the list: the page open
 * at its address closed and opened again under the keys typed into its title
 * and first lines, which went nowhere (2026-11-30, NAS condition, CPU ×4: a
 * new page from the sidebar while the list read the previous page's ⌘Z of
 * "페이지 위치:" asked for was on its way, 2 of 48). Such a read keeps them as
 * shown; one begun after the server made them lists them as it holds them.
 */

// The whole list reads begun, and for each page made here the count of them
// when the server answered its making: none yet while it is being made.
let readsBegun = 0;
const answeredAt = new Map<string, number>();
const MAKING = Number.POSITIVE_INFINITY;
const MOST = 512;

/** A page made here that the server hasn't made yet. */
export function notePageMaking(pageId: string) {
  if (!answeredAt.has(pageId)) answeredAt.set(pageId, MAKING);
}

/**
 * The server answered a page's making, now: the reads begun from now on
 * list it as the server holds it. The last answer heard counts (a page kept
 * here is answered as kept first, then as made).
 */
export function notePageMade(pageId: string) {
  answeredAt.delete(pageId);
  answeredAt.set(pageId, readsBegun);
  if (answeredAt.size > MOST) answeredAt.delete(answeredAt.keys().next().value as string);
}

/** A whole page list read begins: what its answer keeps of the pages made here, and the end of what it reads behind. */
export function pageListReadBegins() {
  const at = (readsBegun += 1);
  return {
    /**
     * The pages kept for the server (`pending`) and those shown made here
     * since the read began or not made yet, as shown.
     */
    made(pending: readonly Page[] | null, shown: readonly Page[]): Page[] {
      const ahead = new Set([...answeredAt].flatMap(([pageId, answered]) => answered >= at ? [pageId] : []));
      if (!ahead.size) return [...pending ?? []];
      const madeShown = shown.filter((page) => ahead.has(page.id)), shownIds = new Set(madeShown.map(({ id }) => id));
      return [...(pending ?? []).filter((page) => !shownIds.has(page.id)), ...madeShown];
    },
    /** Its answer shown: what was made before it began is listed as it read it. */
    listed() {
      for (const [pageId, answered] of answeredAt) if (answered < at) answeredAt.delete(pageId);
    },
  };
}
