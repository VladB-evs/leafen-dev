import { noteFieldLeft } from "@/components/editor/focusLeavingKeys";
import { phoneScreen } from "@/lib/screenKind";

/**
 * On a phone a comment sent by its button leaves its box, the keyboard going
 * down with the caret, as Notion's (seen 2026-11-29 in iPhone Safari, a new
 * discussion under a title and two replies: the keyboard went after each,
 * the next line written into only after a tap). On a desktop the box keeps
 * or takes back the caret. Call it once the send has begun, so an answer
 * that would give the caret back finds the box left (caretMayComeBack).
 */
export function leaveCommentBoxOnPhone(send: HTMLElement) {
  if (!phoneScreen()) return;
  noteFieldLeft();
  // The box's field, or the button itself where a press gives it the focus.
  const box = send.closest("[data-comment-reply-box], [data-comments-composer]");
  const active = document.activeElement;
  if (!box || !(active instanceof HTMLElement) || !box.contains(active)) return;
  window.getSelection()?.removeAllRanges();
  active.blur();
}
