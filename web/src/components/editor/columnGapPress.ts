import type { Dispatch, SetStateAction } from "react";
import { placeChoice } from "./blockOccurrences";
import type { EditorSelection } from "./editorRuntimeTypes";
import { dropTextRangeIn, editorRootOf } from "./editorScope";

/**
 * A press on the gap between two columns that drags nothing chooses their
 * list, as Notion's (seen 2026-12-04 in Chrome, three columns, no script in
 * the page before the press: the whole list washed as chosen, and a letter
 * typed next went nowhere); it chose nothing, and the caret stayed where it
 * had been. Chosen, the list leaves no caret, as a block a press chooses
 * (BlockFrame). A press in a column's room under its blocks goes to the
 * column's end (columnRoomPress).
 */
export function chooseListFromGap(gap: HTMLElement, listId: string | null, setSelection: Dispatch<SetStateAction<EditorSelection>>) {
  if (!listId) return;
  const at = gap.closest<HTMLElement>("[data-native-column-list]")?.dataset.nativeOccurrence || listId;
  setSelection(placeChoice(new Set([listId]), [[listId, at]]));
  if (document.activeElement instanceof HTMLElement && document.activeElement.isContentEditable) document.activeElement.blur();
  dropTextRangeIn(editorRootOf(gap));
}
