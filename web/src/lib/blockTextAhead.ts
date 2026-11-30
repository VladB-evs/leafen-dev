import type * as Y from "yjs";
import { BLOCK_TEXT_ROOT_PREFIX } from "./blockTextEditing";
import { yTextToRichText } from "./collaborationCrdtCodec";
import type { TextSpan } from "./types";

// The longest a line's text is shown ahead of its collaborative text: the
// page's room out of reach meanwhile, the line shows what the room holds.
const AHEAD_LIMIT_MS = 30_000;

// By page document, the text each block's line shows while its own is empty;
// `leaving` while the text the move takes is still in the line (showBlockTextAhead).
type Ahead = { spans: TextSpan[]; leaving: boolean };
const ahead = new WeakMap<Y.Doc, Map<string, Ahead>>();

type TextReads = { spans: WeakMap<object, TextSpan[]>; changing: boolean };
const reads = new WeakMap<Y.Doc, TextReads>();

/**
 * A text's spans, the same ones while it stays as it was: the page's lines
 * are drawn again from them after each change of its blocks, and the
 * engine keeps a line's drawing whose block and spans are the ones it was
 * drawn from (nativeTiptapBlocks). Read anew each time, every line of a
 * long page was made again for each Enter (2026-11-14). A text's spans go
 * as a change to it is told, and while the page's changes are being made
 * and told, a text is read as it is, not kept.
 */
function ownRichText(document: Y.Doc, text: Y.Text): TextSpan[] {
  let kept = reads.get(document);
  if (!kept) {
    const made: TextReads = { spans: new WeakMap(), changing: false };
    document.on("beforeAllTransactions", () => { made.changing = true; });
    document.on("beforeObserverCalls", (transaction: Y.Transaction) => {
      for (const type of transaction.changed.keys()) made.spans.delete(type);
      for (const type of transaction.changedParentTypes.keys()) made.spans.delete(type);
    });
    document.on("afterAllTransactions", () => { made.changing = false; });
    reads.set(document, kept = made);
  }
  if (kept.changing || document._transaction) return yTextToRichText(text) ?? [];
  const found = kept.spans.get(text);
  if (found) return found;
  const spans = yTextToRichText(text) ?? [];
  kept.spans.set(text, spans);
  return spans;
}

/**
 * The text a block's line shows: its collaborative text, or, while that is
 * empty, the text shown ahead of it (showBlockTextAhead), which its own text
 * ends once it has come: emptied later, the line is empty. The text a move
 * takes, still in the line as it is shown ahead, is not one that came.
 */
export function blockRichText(document: Y.Doc, blockId: string): TextSpan[] {
  const own = ownRichText(document, document.getText(BLOCK_TEXT_ROOT_PREFIX + blockId));
  const held = ahead.get(document);
  const shown = held?.get(blockId);
  if (own.length) {
    if (shown && !shown.leaving) held?.delete(blockId);
    return own;
  }
  return shown?.spans ?? own;
}

/** Each block's text as the page holds it now, for showBlockTextAhead later; empty lines left out. */
export function blockTextsNow(document: Y.Doc, blockIds: Iterable<string>): Map<string, TextSpan[]> {
  const texts = new Map<string, TextSpan[]>();
  for (const id of blockIds) {
    const spans = blockRichText(document, id);
    if (spans.length) texts.set(id, spans);
  }
  return texts;
}

/**
 * Follows a line's text that a move takes, till its next change: `settle(true)`
 * once the room took it away (the text shown ahead stays till the text that
 * comes back), `settle(false)` for any other change — the person's own, or the
 * room's that leaves words in it — which ends the text shown ahead. `current`
 * says whether that text is still the one shown; returns how to stop. Let go
 * of once: yjs says in the console when a listener no longer there is let go.
 */
function followLeaving(text: Y.Text, current: () => boolean, settle: (gone: boolean) => void) {
  let following = true;
  const stop = () => {
    if (!following) return;
    following = false;
    text.unobserve(heard);
  };
  const heard = (event: Y.YTextEvent) => {
    stop();
    if (current()) settle(!event.transaction.local && text.length === 0);
  };
  text.observe(heard);
  return stop;
}

/**
 * Lines whose text the server is bringing back into the page — blocks a ⌘Z
 * takes back from the page they were moved to — shown with that text at the
 * press (a press answers on the next frame; the
 * server moves a block's text with it, so drawn back before its text came,
 * the line stood empty some 300 ms on a NAS-class server). A line's own text
 * takes its place as it comes; the rest goes at the returned release, or
 * after AHEAD_LIMIT_MS. Only the screen shows it: nothing is written.
 *
 * A line whose text the move takes is still here when the room hasn't told
 * this page yet that it left (a ⌘Z right after the move): that text is not
 * the one coming back, and the line keeps the text shown ahead through the
 * room's taking it away, till the text that comes back (seen 2026-11-30:
 * a line drawn back with its words stood empty 0.3–0.9 s, NAS, CPU ×2, for
 * "/페이지 위치:" then ⌘Z at once in 18 of 28 tries and ⌘⇧P then ⌘Z in 4 of
 * 5). The person's own change of it meanwhile ends the text shown ahead, the
 * line showing what it holds.
 */
export function showBlockTextAhead(document: Y.Doc, texts: ReadonlyMap<string, TextSpan[]>): () => void {
  if (!texts.size) return () => undefined;
  const held = ahead.get(document) ?? new Map<string, Ahead>();
  ahead.set(document, held);
  const shown = new Map<string, Ahead>();
  const stops: (() => void)[] = [];
  for (const [id, spans] of texts) {
    const text = document.getText(BLOCK_TEXT_ROOT_PREFIX + id);
    const entry: Ahead = { spans, leaving: text.length > 0 };
    held.set(id, entry);
    shown.set(id, entry);
    if (entry.leaving) stops.push(followLeaving(text, () => held.get(id) === entry, (gone) => {
      if (gone) entry.leaving = false;
      else held.delete(id);
    }));
  }
  let released = false;
  const release = () => {
    if (released) return;
    released = true;
    window.clearTimeout(limit);
    for (const stop of stops) stop();
    for (const [id, entry] of shown) if (held.get(id) === entry) held.delete(id);
  };
  const limit = window.setTimeout(release, AHEAD_LIMIT_MS);
  return release;
}
