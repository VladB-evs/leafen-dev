/**
 * The chosen cells taking an input method's text themselves
 * (chosenCellComposition.ts), each with what lets it go. A cell taking it
 * keeps the focus from its own fields — the focus put in one stays on the
 * cell — so whatever opens a field of a chosen cell lets it go first.
 */
const taking = new WeakMap<HTMLElement, () => void>();

/** Notes `cell` as taking an input method's text, until `release` (or releaseCellComposition). */
export function holdCellComposition(cell: HTMLElement, release: () => void) {
  taking.set(cell, release);
}

/** Whether `cell` takes an input method's text now. */
export function cellTakesComposition(cell: HTMLElement): boolean {
  return taking.has(cell);
}

/** Lets `cell` take no input method's text any more, as before its field takes the focus. */
export function releaseCellComposition(cell: HTMLElement) {
  const release = taking.get(cell);
  if (!release) return;
  taking.delete(cell);
  release();
}
