import { pressedByFinger } from "@/lib/lastPress";
import { phoneScreen } from "@/lib/screenKind";

/** The mark on a picture a press may show full screen: one drawn that links nowhere (ImageBlock). */
export const PICTURE_VIEW_MARK = "data-picture-view";

/** Whether this press was a finger's tap on a phone. */
function phoneTap() {
  return pressedByFinger() && phoneScreen();
}

/**
 * Whether a press on a picture shows it full screen (BlockImagePreview)
 * rather than choosing its block: where the page can't be edited, as
 * Notion's (seen 2026-11-15 on a locked page), and a finger's tap on a
 * phone where it can, as Notion's Android app (seen 2026-12-02 on a Galaxy
 * A90 three times, a large picture and two in columns: the view came up at
 * once, and closed by its × left the page with no block chosen and no
 * keyboard). A tablet's tap chooses the block, as Notion's iPad page does in
 * Safari (seen the same day at 834: the picture's block chosen in blue).
 */
export function pressShowsPicture(readOnly: boolean) {
  return readOnly || phoneTap();
}

/** Whether this press, a phone's tap on a picture that shows full screen, chooses no block. */
export function tapShowsPicture(target: EventTarget | null) {
  return phoneTap() && target instanceof Element && Boolean(target.closest(`[${PICTURE_VIEW_MARK}]`));
}
