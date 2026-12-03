import type { FirstRunStep } from "./firstRunSteps";

// A first run step passed, or the steps ended, goes to the server through a
// list kept in this browser for the account: the press is noted here first
// and leaves the list once the server has it. One the server couldn't be
// reached for stays — through a reload, in the account's other tabs — and
// goes once the server answers again, before the steps are read
// (firstRunSteps.ts), as the page's own changes go once connected
// (2026-12-02: the agents step's "나중에" pressed on a phone with the
// connection lost closed the step there, and the step came back after a
// reload and on the computer, the press never sent). Each names the round
// of the steps it was pressed in, so steps Settings brought back meanwhile
// are not passed or ended by it (internal/app/setup_routes.go).

/** A step done or left for later, or the steps ended (`finish`), with the round it was pressed in. */
export type FirstRunWrite = ({ step: FirstRunStep; done: boolean } | { finish: true }) & { round?: number };

const storageKey = (userId: string) => `leafen:first-run-unsent:${userId}`;

// Where the browser keeps nothing, the list is this page's alone.
const held = new Map<string, FirstRunWrite[]>();
let pageAlone = false;

const isWrite = (value: unknown): value is FirstRunWrite => {
  if (!value || typeof value !== "object") return false;
  const write = value as Record<string, unknown>;
  if (write.round !== undefined && typeof write.round !== "number") return false;
  // A step the server doesn't know it turns down, and the press leaves the list.
  return write.finish === true || (typeof write.step === "string" && typeof write.done === "boolean");
};

/** The presses kept for the account that the server doesn't have yet, oldest first. */
export function unsentFirstRunWrites(userId: string): FirstRunWrite[] {
  if (pageAlone) return held.get(userId) ?? [];
  try {
    const kept: unknown = JSON.parse(localStorage.getItem(storageKey(userId)) ?? "[]");
    return Array.isArray(kept) ? kept.filter(isWrite) : [];
  } catch {
    return [];
  }
}

function keepList(userId: string, writes: FirstRunWrite[]) {
  held.set(userId, writes);
  if (pageAlone) return;
  try {
    if (writes.length === 0) localStorage.removeItem(storageKey(userId));
    else localStorage.setItem(storageKey(userId), JSON.stringify(writes));
  } catch {
    // Kept for this page alone from now on.
    pageAlone = true;
  }
}

/** Notes a press at the list's end: a later press of the same step, or a second end, stands for the one before. */
export function noteFirstRunWrite(userId: string, write: FirstRunWrite) {
  const same = (kept: FirstRunWrite) => ("finish" in kept && "finish" in write)
    || ("step" in kept && "step" in write && kept.step === write.step);
  keepList(userId, [...unsentFirstRunWrites(userId).filter((kept) => !same(kept)), write]);
}

/** The first press the server now has, or turned down for good, leaves the list. */
export function forgetFirstRunWrite(userId: string, write: FirstRunWrite) {
  const writes = unsentFirstRunWrites(userId);
  const at = writes.findIndex((kept) => JSON.stringify(kept) === JSON.stringify(write));
  if (at >= 0) keepList(userId, [...writes.slice(0, at), ...writes.slice(at + 1)]);
}
