import { tellPagesNotYetMade } from "./pagesNotYetMade";

// The pages a move of blocks makes on the server — lines put in another page
// as pages there ("페이지 위치:", block_move_departure.go) — till it has:
// listed and linked here from the press, what asks the server about one, as
// its link's card on a hover, waits until the move has made it, as for a page
// made here (pagesNotYetMade.ts), rather than being told it isn't there
// (2026-11-30: a 404 for the card read a second after the press, NAS-class
// server).
const making = new Map<string, number>();
const listeners = new Set<() => void>();
tellPagesNotYetMade({
  has: (pageId) => making.has(pageId),
  ready: () => Promise.resolve(),
  subscribe(listener) {
    listeners.add(listener);
    return () => { listeners.delete(listener); };
  },
});

/** The pages are being made by a move: what asks the server about them waits until `moved` settles, made or refused. */
export function holdPagesUntilMoved(pageIds: readonly string[], moved: Promise<unknown>) {
  for (const pageId of pageIds) making.set(pageId, (making.get(pageId) ?? 0) + 1);
  const done = () => {
    for (const pageId of pageIds) {
      const left = (making.get(pageId) ?? 1) - 1;
      if (left > 0) making.set(pageId, left); else making.delete(pageId);
    }
    for (const listener of [...listeners]) listener();
  };
  void moved.then(done, done);
}
