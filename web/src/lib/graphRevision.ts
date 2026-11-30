/**
 * Moves the position a page's graph is known to be at to a change the page
 * just saved, when that change follows the position: a change another
 * writer (a person, an automation) made in between isn't shown yet, so the
 * position stays where the page is, and the room's notice of that change
 * still finds the page behind it and reads it again (2026-11-02: an
 * automation's value hid behind the next edit until reload).
 */
export function advanceGraphRevision(revision: { current: number }, cursor: number) {
  if (cursor === revision.current + 1) revision.current = cursor;
}

/**
 * Whether a read of a page answered at position `readAt` stands behind the
 * position the page shows by now: a later change drawn while it was on its
 * way (the room's word of it, or a follow of the page's changes) holds what
 * the read doesn't. Drawn, it would put the page back before that change,
 * and nothing reads it again, as the room's word of the change was heard
 * already: a line another person deleted while the server was away stood
 * again, empty — its words had gone with the delete — until a reload
 * (2026-11-29: the page's read on the server's return, slow to answer,
 * came back after the follow that drew that delete).
 */
export function readBehindShown(revision: { current: number }, readAt: number) {
  return readAt < revision.current;
}

// How many times a whole read left behind is made in all (readNotBehind).
const READS_LEFT_BEHIND_MOST = 3;

/**
 * A read of a page's whole graph that a later position drawn meanwhile left
 * behind (readBehindShown), read again: the server holds that change by
 * then, and what the read is for (what the server holds of the page's own
 * changes, one refused rolled back) still comes. Each read again may meet
 * another change drawn meanwhile; the last of READS_LEFT_BEHIND_MOST stands
 * as the server's own position.
 */
export async function readNotBehind<Read extends { snapshotRevision: number }>(
  revision: { current: number },
  read: () => Promise<Read | null>,
): Promise<Read | null> {
  let answer = await read();
  for (let reads = 1; answer && reads < READS_LEFT_BEHIND_MOST && readBehindShown(revision, answer.snapshotRevision); reads += 1) answer = await read();
  return answer;
}
