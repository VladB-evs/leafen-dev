import { blockAnchorId } from "@/components/editor/blockHandleModel";
import { shownBlockElement } from "@/lib/shownBlockCopy";
import { MARGIN_ANCHOR_RISE } from "./marginDiscussionLayout";

const rowCell = (blockId: string) => `[data-table-cell^="${CSS.escape(`${blockId}:`)}"]:not([data-table-covered])`;

/**
 * Where a block stands for its discussions: its drawn box — the shown copy's,
 * or the one inside `root` — or, for a simple table's row, which draws no box
 * of its own (its cells stand in the table's grid), its first cell shown.
 */
export function commentBlockElement(blockId: string, root?: ParentNode): HTMLElement | null {
  if (typeof document === "undefined") return null;
  const own = root ? root.querySelector<HTMLElement>(`#${CSS.escape(blockAnchorId(blockId))}`) : shownBlockElement(blockId);
  return own ?? (root ?? document).querySelector<HTMLElement>(rowCell(blockId));
}

// What holds a block's own words as drawn: its box, or a simple table row's
// element, which its cells' words stand in.
const WORDS_HOLDER = '[id^="block-"], [data-table-row-id]';

/** The element holding a block's own words — a table row's as well — as drawn. */
export function commentWordsHolder(blockId: string): HTMLElement | null {
  if (typeof document === "undefined") return null;
  return shownBlockElement(blockId) ?? document.querySelector<HTMLElement>(`[data-table-row-id="${CSS.escape(blockId)}"]`);
}

/** Whether a mark stands in the block's own words, not a block or row inside it. */
export function inCommentWordsHolder(mark: Element, holder: Element) {
  return mark.closest(WORDS_HOLDER) === holder;
}

/** The block whose words an element stands in: a table cell's, its row. */
export function commentWordsBlockId(element: Element): string | null {
  const holder = element.closest<HTMLElement>(WORDS_HOLDER);
  return holder ? holder.getAttribute("data-table-row-id") ?? holder.id.slice("block-".length) : null;
}

/**
 * Where a discussion stands while the page has it by a block no longer drawn:
 * the block holding its mark now, inside `root` — a line joined into the one
 * above takes its words and their mark along, and the page's discussions read
 * again name that block (comment_original_gone.go).
 */
export function commentMarkBlockElement(threadId: string, root: ParentNode): HTMLElement | null {
  const mark = root.querySelector(`[data-rt-editable] [data-comment-id~="${CSS.escape(threadId)}"]`);
  const blockId = mark ? commentWordsBlockId(mark) : null;
  return blockId ? commentBlockElement(blockId, root) : null;
}

/** A simple table row's cell (from 0) as drawn: the field holding its words. */
export function commentCellText(blockId: string, cell: number): HTMLElement | null {
  return document.querySelector<HTMLElement>(`[data-table-cell="${CSS.escape(`${blockId}:${cell}`)}"] [data-rt-editable]`);
}

/**
 * The top a block's cards stand by (MARGIN_ANCHOR_RISE over it, a new
 * comment's field DRAFT_DROP under that): its box's, or for a table row's
 * cell 2 over the cell's, as Notion's card by a cell's words stands 9.5 over
 * the cell's box and its new comment's field 4.5 under it (seen 2026-11-22
 * in Chrome at 1440, a second and a third row, two pages).
 */
export function commentBlockTop(element: Element): number {
  return element.getBoundingClientRect().top - (element.hasAttribute("data-table-cell") ? ROW_RISE : 0);
}

const ROW_RISE = 2;

/** A new comment's field on words stands lower than a card: 6.5px under its block's top, as Notion's (seen 2026-11-12: 226.5 by a block at 220). */
const DRAFT_DROP = 14;
// A discussion on the block itself, no words marked, stands 18 over what the
// block draws, and its new comment's field 4 over the top of what the block
// draws within its room: the 8px a block keeps over its picture, player,
// code, callout or table, or none over a file's row, which a file draws from
// its top, as Notion's (seen 2026-12-03 in Chrome at 1440 in two tabs:
// fields 336, 504, 614 and 350 by a file, an audio, a picture and a PDF at
// 340, 500, 610 and 346, the discussions then 18 over each block's top).
const BLOCK_CARD_RISE = 18;
const BLOCK_ROOM = 8;
const BLOCK_DRAFT_RISE = 4;
const BLOCKS_WITHOUT_ROOM: ReadonlySet<string> = new Set(["file"]);

/** The room a block keeps over what it draws (BLOCK_ROOM, or none over a file's row), and as much under it. */
function blockRoom(element: Element) {
  const kind = element.closest<HTMLElement>("[data-block-type]")?.dataset.blockType;
  return kind && BLOCKS_WITHOUT_ROOM.has(kind) ? 0 : BLOCK_ROOM;
}

// The kinds that draw a box rather than a line of words: a card under or
// over one keeps 4px off the box within its room (anchoredCardPlace).
const DRAWN_BOX_KINDS: ReadonlySet<string> = new Set(["file", "image", "video", "audio", "pdf", "embed", "code", "callout", "equation", "bookmark"]);

/**
 * The box a block draws within the room it keeps over and under it — a
 * file's row, a picture, a player, a PDF, code, a callout — or null for a
 * block of words or of other blocks. A card opened under such a block on a
 * page with no room beside its text stands 4px under the box, or 4px over it
 * where it goes above, as Notion's (seen 2026-12-03 in Chrome at 1054, two
 * tabs at different times: a new comment's 502 under a file at 458–498, 414
 * and 390 under audio ending at 418 and 394, 540 under a picture ending at
 * 544, 354 under code ending at 358.4; a discussion opened from its mark
 * 324 and 294 under files ending at 320 and 290, 244 and 312 under audio
 * ending at 248 and 316, and ending at 528 over a PDF from 524).
 */
export function commentDrawnBox(block: Element | null | undefined): DOMRect | null {
  const kind = block?.getAttribute("data-block-type");
  if (!block || !kind || !DRAWN_BOX_KINDS.has(kind)) return null;
  const box = block.getBoundingClientRect(), room = blockRoom(block);
  return new DOMRect(box.left, box.top + room, box.width, Math.max(0, box.height - 2 * room));
}

/** What a block draws, below any room it keeps over it: a table's grid, else the block. */
function drawnTop(element: Element) {
  const grid = element.closest('[data-kind="table"]') ? element.querySelector('[role="table"]') : null;
  return (grid ?? element).getBoundingClientRect().top;
}

// A heading's words stand under room its block keeps over them: a discussion
// on them stands by their first line, 9 over it.
const FIRST_LINE_RISE = 9;

/**
 * The top a discussion on a block's words stands by: the block's, or — a
 * heading, whose block keeps room over its words — 9 over its words' first
 * line, as Notion's (seen 2026-11-22 in Chrome at 1440: cards 315.5, 430.5
 * and 533.2 by headings 1–3 whose first lines stand at 332, 447 and 550.2 in
 * blocks at 300, 419 and 526.2; a paragraph's 212.5 by its block at 220, its
 * line at 228). A caption's words and a cell's stand by the block or row.
 */
function wordsTop(element: Element) {
  const top = commentBlockTop(element);
  if (element.hasAttribute("data-table-cell")) return top;
  const words = [...element.querySelectorAll<HTMLElement>("[data-rt-editable]")].find((field) => !field.closest("[data-native-caption]"));
  if (!words) return top;
  return Math.max(top, words.getBoundingClientRect().top + (Number.parseFloat(getComputedStyle(words).paddingTop) || 0) - FIRST_LINE_RISE);
}

/**
 * Where a block's discussion card stands, from `origin`. One on words — a
 * block's text, a caption's, a cell's — stands MARGIN_ANCHOR_RISE over the
 * top its words stand by (wordsTop). One on the block itself, no words marked — a
 * table, a picture — stands 18 over what the block draws, as Notion's block
 * discussions (seen 2026-11-22 in Chrome at 1440, two pages: a table's card
 * 258.5 by its grid at 276 under the block's 16px of room; a code block's and
 * a callout's — on the block, unmarked, in Notion — 556 and 824.4 by blocks at
 * 574 and 842.4).
 */
export function commentCardTop(element: Element, origin: number, onWords: boolean) {
  return onWords ? Math.round(wordsTop(element) - origin) - MARGIN_ANCHOR_RISE : Math.round(drawnTop(element) - origin) - BLOCK_CARD_RISE;
}

/**
 * Where a block's new comment's field stands: 14 under a card on words, or for
 * the block itself 4 over what it draws under its room (blockRoom) — Notion's
 * 264 by a table at 260, 578 and 846.4 by blocks at 574 and 842.4, 336 by a
 * file's row at 340.
 */
export function commentDraftTop(element: Element, origin: number, onWords: boolean) {
  return onWords ? Math.round(wordsTop(element) - origin) - MARGIN_ANCHOR_RISE + DRAFT_DROP
    : Math.round(commentBlockTop(element) - origin) + blockRoom(element) - BLOCK_DRAFT_RISE;
}
