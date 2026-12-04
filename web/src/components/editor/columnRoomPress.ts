import type { GraphBlock } from "@/contentGraph";
import { afterSoftKeyboard } from "@/lib/softKeyboard";
import { editorBlockChildren } from "./editorBlockIndex";
import type { NativeEditorGraphAdapter } from "./editorRuntimeTypes";
import { focusEditable, focusEditableNextFrame, holdTypingForCaret } from "./focus";
import styles from "./editorStyles.generated.module.css";

/** A press in a column's room under its blocks: the column it falls in. */
export type ColumnRoomPress = { column: string };

/**
 * The column whose room under its blocks a press at `point` lands in, or
 * null. A list's columns stand only as tall as their blocks (NativeTiptap
 * .columns), so the room under a shorter column's blocks is the list's row
 * of columns itself: the press falls in the column whose width it is under.
 * A press on a block in the column, on the gap's handle between two columns
 * or in the list's own frame around the row is no press in a column's room.
 */
export function pressedColumnRoom(target: Element, point: { x: number; y: number }): ColumnRoomPress | null {
  const list = target.closest<HTMLElement>(`.${styles.blockGroup}`);
  if (list?.dataset.blockType !== "column_list") return null;
  const columns = [...list.querySelectorAll<HTMLElement>("[data-native-column]")]
    .filter((column) => column.closest(`.${styles.blockGroup}`) === list);
  const row = columns[0]?.parentElement?.parentElement;
  if (!row?.contains(target)) return null;
  // Its own columns only: a list in a column stands in that column too.
  // Stacked, a phone's, the press under one falls in the last above it.
  const inside = target.closest<HTMLElement>("[data-native-column]");
  const column = inside && columns.includes(inside) ? inside : columns.filter((candidate) => {
    const box = candidate.getBoundingClientRect();
    return box.left <= point.x && point.x <= box.right && box.top <= point.y;
  }).at(-1);
  const id = column?.querySelector<HTMLElement>("[data-column-id]")?.dataset.columnId;
  if (!column || !id) return null;
  // Under its blocks only: its last block's foot, a nested block's too.
  const blocks = [...column.querySelectorAll<HTMLElement>(`.${styles.blockGroup}`)]
    .filter((block) => block.closest("[data-native-column]") === column);
  const foot = blocks.reduce((bottom, block) => Math.max(bottom, block.getBoundingClientRect().bottom), column.getBoundingClientRect().top);
  return point.y >= foot ? { column: id } : null;
}

/**
 * A press in a column's room under its blocks puts the caret at the
 * column's end, as Notion's (seen 2026-12-04 in Chrome, two and three
 * columns, no script in the page before the press, a letter typed after it):
 * in the column's last line when it is an empty paragraph, else in a new
 * empty paragraph made after its last block — a line with words, a picture,
 * a database alike — and never a choice of the whole list, which it was:
 * what was typed next went nowhere. The gap between two columns chooses the
 * list (NativeTiptapColumnView).
 */
export function pressColumnRoom(adapter: NativeEditorGraphAdapter, { column }: ColumnRoomPress, finger: boolean) {
  const last = editorBlockChildren(adapter.graph, column).at(-1);
  if (last && emptyParagraph(adapter, last)) return focusEditable(last.id, "end");
  return caretToNewLine(last ? adapter.insertAfter(last.id, "paragraph") : adapter.insertChild(column, "paragraph", {}, null), finger);
}

const emptyParagraph = (adapter: NativeEditorGraphAdapter, block: GraphBlock) =>
  block.type === "paragraph" && !adapter.text(block) && editorBlockChildren(adapter.graph, block.id).length === 0;

/**
 * The caret to a line just made by a press. It has no caret until the page
 * draws it: what is typed before then waits for it (2026-11-05: on a busy
 * page the first letters, or the whole first line, went nowhere). After a
 * finger's tap it waits for the keyboard as well, which the tap raises for
 * what holds the typing: on a phone a caret moved before the keyboard is up
 * lets it go (2026-11-09: the new line had its caret and the tools, but no
 * keyboard).
 */
export function caretToNewLine(created: GraphBlock | null, finger: boolean) {
  if (!created) return false;
  holdTypingForCaret();
  if (finger) afterSoftKeyboard(() => focusEditable(created.id, "start"));
  else focusEditableNextFrame(created.id, "start");
  return true;
}
