import { appleTouchDevice } from "./iosViewport";
import { phoneScreen } from "./screenKind";

/**
 * iPhone Safari raises its keyboard only for a field focused in the tap
 * itself: a field the tap draws and focuses a frame on takes the caret with
 * the keyboard down, a second tap needed to type (seen 2026-12-02 in the iOS
 * simulator at 402: a thread's "↩"), where Android Chrome raises it. Called in
 * the tap, this focuses a field of its own out of sight, so the keyboard comes
 * now; the field drawn takes the focus from it and the keyboard stays up.
 * Gives what lets it go once that field has had its frame — it leaves, and the
 * keyboard with it, if nothing took the focus. Elsewhere it does nothing.
 */
export function keepKeyboardUpInTap(): () => void {
  if (typeof document === "undefined" || !appleTouchDevice() || !phoneScreen()) return () => {};
  const keeper = document.createElement("input");
  keeper.setAttribute("aria-hidden", "true");
  keeper.tabIndex = -1;
  keeper.dataset.keyboardInTap = "true";
  // Its words 16px, so Safari doesn't zoom the page in to it; in the screen's middle, so nothing scrolls to it.
  Object.assign(keeper.style, {
    position: "fixed", top: "50%", left: "0", width: "1px", height: "1px", padding: "0", border: "0", opacity: "0", fontSize: "16px",
  });
  document.body.append(keeper);
  keeper.focus({ preventScroll: true });
  return () => {
    if (document.activeElement === keeper) keeper.blur();
    keeper.remove();
  };
}
