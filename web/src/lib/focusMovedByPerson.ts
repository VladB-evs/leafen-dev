/**
 * Whether the person moved the focus while a closing waited to give it back.
 * A window or menu gives the focus back once its closing is painted, a frame
 * on (giveFocusBack, overlayLayer's focusOpenerAfterPaint); a frame can come
 * late — a busy page, or none drawn until the next input — and a Tab or an
 * arrow pressed meanwhile had moved the focus on, which the give-back then
 * took back (2026-11-30: a list row's menu closed by Escape gave the row the
 * focus, Tab went on to its title's pencil, and the frame the pointer's next
 * move drew gave the row the focus again, so Enter opened the row). A key
 * or press since the closing asked, with the focus now on something else
 * than nothing or the place it goes to, is the person's: the closing gives
 * nothing back. A key that moves no focus (a letter typed before the frame,
 * into nothing) leaves the give-back as it was.
 */
let inputs = 0;
let listening = false;

function listen() {
  if (listening || typeof window === "undefined") return;
  listening = true;
  const count = () => { inputs += 1; };
  window.addEventListener("keydown", count, true);
  window.addEventListener("pointerdown", count, true);
}

/** Marks the moment a closing asks to give the focus back later. */
export function giveBackAsked(): number {
  listen();
  return inputs;
}

/** Whether the person moved the focus since `asked` (giveBackAsked), elsewhere than `to`. */
export function focusMovedSince(asked: number, to?: Element | null): boolean {
  if (inputs === asked) return false;
  const active = document.activeElement;
  return Boolean(active?.isConnected && active !== document.body && active !== document.documentElement && active !== to);
}
