import type { ContentGraph, GraphOperation } from "@/contentGraph";
import { graphChangesCarried } from "./graphChangesCarried";

type LocalGraphListener = (before: ContentGraph, after: ContentGraph, operations: readonly GraphOperation[]) => void;

// By page document, the history its blocks' changes made here go to (nativeEditorUndoOwner).
const listeners = new WeakMap<object, LocalGraphListener>();

/**
 * Where an editor's adapter tells the changes made through it: to the history
 * of its page document, whichever of the page's adapters makes them. The page
 * draws a new adapter each time it draws, which its history took up only once
 * that draw was done (the editor's sync, a microtask on): a change made through
 * the newest before then — a menu's command made as the page drew behind a
 * press — reached no history, and its ⌘Z took back what came before it, the
 * command left as it was ("/페이지 위치:" right after a line was typed, then
 * ⌘Z: the line typed went, the line made a page stayed, 2026-11-30, NAS
 * condition, CPU ×4, 3 of 8). An adapter with no document keeps its own.
 */
export function localGraphChanges(document: object | null) {
  const key = document ?? {};
  return {
    observe(listener: LocalGraphListener) {
      listeners.set(key, listener);
      return () => { if (listeners.get(key) === listener) listeners.delete(key); };
    },
    tell(before: ContentGraph, after: ContentGraph, operations: readonly GraphOperation[]) {
      // A change a request of its own carries is no step of the history (graphChangesCarried.ts).
      if (!graphChangesCarried()) listeners.get(key)?.(before, after, operations);
    },
  };
}
