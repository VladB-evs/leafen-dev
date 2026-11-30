// Escape and Tab pressed by the person, counted: a field left with them stays
// left, as one left with a press (caretMayComeBack; 2026-11-29: a comment sent
// with Enter, then Escape at once — the send's answer, a second on, took the
// caret back into the box, and the next keys went there). A key that ends an
// input method's word isn't one. A field the app leaves for the person — a
// comment sent from a phone (phoneCommentSend.ts) — is counted too.
import { imeComposing } from "@/lib/fieldKeyBoundary";

let leavingKeys = 0;
let counting = false;

/** How many times the person has pressed Escape or Tab since the count began. */
export function leavingKeysSoFar(): number {
  if (!counting && typeof document !== "undefined") {
    counting = true;
    document.addEventListener("keydown", (event) => {
      if (event.isTrusted && !imeComposing(event) && (event.key === "Escape" || event.key === "Tab")) leavingKeys += 1;
    }, { capture: true, passive: true });
  }
  return leavingKeys;
}

/** Counts a field left on purpose, which then stays left. */
export function noteFieldLeft() {
  leavingKeys += 1;
}
