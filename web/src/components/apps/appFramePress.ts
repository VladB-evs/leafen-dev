// Whether the person has just pressed something inside one app's frame — the
// one a call came from — and not in Leafen around it or in another app's
// frame. An action whose app marks it pressApproves runs at such a press
// without Leafen's approval window (appCalls.ts, docs/apps.md "Actions and
// approvals"). Leafen can't see into a frame, so it reads only what the
// browser tells its own page: that a press happened within the last few
// seconds (navigator.userActivation — a press inside a frame activates the
// page around it too), that focus is in that frame (a press in Leafen or in
// another frame takes focus there), and that Leafen's own page saw no press
// of its own lately (one that kept focus in the frame). What the frame says
// of itself counts for nothing. A browser that can't tell asks as before.

/** Longer than a browser keeps a press's activation (Chrome: five seconds),
 * and no longer: opening the app from Leafen's sidebar is a press here. */
const OWN_PRESS_GAP_MS = 6_000;

let ownPressAt = Number.NEGATIVE_INFINITY;

if (typeof window !== "undefined") {
  const own = (event: Event) => {
    if (event.isTrusted) ownPressAt = performance.now();
  };
  // Seen first, before anything in Leafen's page can stop it.
  window.addEventListener("pointerdown", own, true);
  window.addEventListener("keydown", own, true);
}

/** The person's press inside this frame set off what it asks now. */
export function pressedInFrame(frame: HTMLIFrameElement | null | undefined): boolean {
  if (!frame || typeof document === "undefined" || typeof navigator === "undefined") return false;
  if (navigator.userActivation?.isActive !== true) return false;
  if (document.activeElement !== frame) return false;
  return performance.now() - ownPressAt > OWN_PRESS_GAP_MS;
}
