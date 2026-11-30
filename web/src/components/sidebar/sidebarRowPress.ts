import type { MouseEvent } from "react";
import { focusForLastPress } from "@/lib/lastPress";
import { onLayersChanged, topLayerZIndex } from "@/lib/overlayLayer";

/**
 * Where a right press opens a row's menu: at the pointer, as a press's
 * (placeAtPoint). A rename chosen in it opens there too (renamePopoverAtPoint).
 */
export type RowPressPoint = { x: number; y: number; pressed: true; rightPress: true };

/**
 * A sidebar row's right press opens its "⋯" menu where it was pressed, not
 * the browser's, and the row (`row`, the pressed element unless given) keeps
 * the focus as the menu closes — ringed after Escape, plain after a press
 * outside — where the menu "⋯" opens leaves it on the page. As Notion's
 * sidebar does for its page, database, favorite, view section and teamspace
 * rows (seen 2026-11-30 in Chrome at 1440, dark, dpr 2, in two tabs, judged
 * after each by the screen and the focus). Shortcut rows and section headings
 * there open the sidebar's own menu instead (SidebarChromeMenu).
 */
export function onRowContextMenu(event: MouseEvent<HTMLElement>, open: (at: RowPressPoint) => void, row: HTMLElement | null = event.currentTarget) {
  // A window its menu drew at the document's root (move, a phone's sheets) is the row's only in React's tree.
  if (!event.currentTarget.contains(event.target as Node)) return;
  event.preventDefault();
  event.stopPropagation();
  if (row) keepFocusAfterMenu(row);
  open({ x: event.clientX, y: event.clientY, pressed: true, rightPress: true });
}

let release: (() => void) | null = null;

// Gives `row` the focus once the menu the press opens has closed by Escape or
// a press outside it, if nothing else took the focus. A choice made in it
// takes the focus where its own action goes.
function keepFocusAfterMenu(row: HTMLElement) {
  release?.();
  const beneath = topLayerZIndex();
  let drawn = false, closedOut = false;
  const keys = (event: KeyboardEvent) => { closedOut = event.key === "Escape"; };
  const presses = (event: PointerEvent) => {
    closedOut = !(event.target instanceof Element && event.target.closest('[role="menu"], [role="dialog"]'));
    // Pressed again before its menu was drawn: nothing to wait for.
    if (!drawn) done();
  };
  const stop = onLayersChanged(() => {
    if (topLayerZIndex() !== beneath) {
      drawn = true;
      return;
    }
    if (!drawn) return;
    const keep = closedOut;
    done();
    if (!keep) return;
    window.requestAnimationFrame(() => {
      const active = document.activeElement;
      if (row.isConnected && (!active || active === document.body)) focusForLastPress(row, { preventScroll: true });
    });
  });
  function done() {
    stop();
    window.removeEventListener("keydown", keys, true);
    window.removeEventListener("pointerdown", presses, true);
    if (release === done) release = null;
  }
  window.addEventListener("keydown", keys, true);
  window.addEventListener("pointerdown", presses, true);
  release = done;
}

/**
 * A rename a row's right press opened gives the row the focus back as it
 * closes, if nothing else took it, as Notion's (seen 2026-11-30 in Chrome at
 * 1440, two tabs, judged after the action: Escape left the row ringed and a
 * letter typed then went nowhere); one "⋯" opened leaves it on the page.
 */
export function focusRowAfterRename(row: HTMLElement | null | undefined) {
  window.requestAnimationFrame(() => {
    const active = document.activeElement;
    if (row?.isConnected && (!active || active === document.body)) focusForLastPress(row, { preventScroll: true });
  });
}
