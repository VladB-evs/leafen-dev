import type { GraphOperation } from "@/contentGraph";

/**
 * Changes a page's editor draws at once that a request of their own carries
 * to the server: lines put in another page as pages there ("페이지 위치:")
 * and their links here, which the move makes there and here as one job
 * (block_move_departure.go); lines moved into a database made pages where
 * they stand, which its move makes before they go in (block_move_rows.go). They are neither sent as the page's own change
 * nor a step of its history, whose ⌘Z is the move's. Sent as the page's
 * change, ahead of the move, the line stood here as a page with its link
 * once the tab was left before the move went (2026-11-30, NAS-class server:
 * the tab closed 0.2 s after the page was chosen, four of four).
 */
let carrying: { pageId: string; operations: GraphOperation[] } | null = null;

/** Makes the changes `make` makes to `pageId` carried; what they were. */
export function carryGraphChanges(pageId: string, make: () => void): GraphOperation[] {
  const outer = carrying, here = { pageId, operations: [] as GraphOperation[] };
  carrying = here;
  try { make(); } finally { carrying = outer; }
  return here.operations;
}

/** Whether the changes made now are carried: no step of the page's history. */
export function graphChangesCarried() {
  return carrying !== null;
}

/** Whether a change to `pageId` its page would send is carried instead; taken in if so. */
export function carriedGraphChange(pageId: string, operations: readonly GraphOperation[]) {
  if (carrying?.pageId !== pageId) return false;
  carrying.operations.push(...operations);
  return true;
}
