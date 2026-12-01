// The motion that gives a side peek its room beside the page, or takes it
// back (usePeekRoom), the latest one started.
let latest: Animation | null = null;
/** The room the page gives a side peek as a motion starts (`from`) and ends (`to`), in px. */
export type PeekRoomChange = { from: number; to: number };
const starts = new Set<(motion: Animation, room: PeekRoomChange) => void>();

/** Tells what reads the page's width that its room is moving (usePeekRoom), before its first frame. */
export function tellPeekRoomMotion(motion: Animation, room: PeekRoomChange) {
  latest = motion;
  for (const start of starts) start(motion, room);
}

/** Calls `start` as each motion of the page's room begins, before its first frame; gives what stops it. */
export function onPeekRoomMotion(start: (motion: Animation, room: PeekRoomChange) => void): () => void {
  starts.add(start);
  return () => { starts.delete(start); };
}

/**
 * The motion giving a side peek its room, or taking it back, while it runs:
 * the widths the page passes through then are gone a frame later, so what
 * one of them would restyle a whole table for can wait for its end
 * (usePageWideTable).
 */
export function peekRoomMotion(): Animation | null {
  return latest?.playState === "running" ? latest : null;
}
