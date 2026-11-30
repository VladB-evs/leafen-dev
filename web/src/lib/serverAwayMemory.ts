import { useSyncExternalStore } from "react";

// What this device knows of servers that don't answer, kept across the app's
// windows and starts: since when each hasn't, and when a request or a check
// last found it so. A server account opened, or a window opened again, while
// its server is known not to answer says so as soon as its own first request
// finds it so, as a lost connection that has lasted its quiet time already
// (SyncStatusBadge) — not after ten more seconds of a screen that looks live
// from what this device kept (2026-11-29: a server down for minutes opened
// from the server accounts' list showed its board as if connected until a
// card was written). The server accounts' list and the workspace menu mark
// the servers it holds.

const KEY = "leafen:v2:servers-away";
// Found away no longer ago than this, a server's time away goes on: nothing
// found it answering meanwhile, as that takes its entry away.
const GOES_ON_MS = 90_000;
// A server still away is written again no sooner than this.
const SEEN_AGAIN_MS = 5_000;
const MAX_SERVERS = 32;

type Entry = { since: number; seen: number };

const listeners = new Set<() => void>();
let snapshot: Record<string, Entry> | null = null;
let followingOtherWindows = false;

function storage(): Storage | null {
  try {
    return globalThis.localStorage ?? null;
  } catch {
    return null;
  }
}

function entryOf(value: unknown): Entry | null {
  if (!value || typeof value !== "object") return null;
  const { since, seen } = value as Record<string, unknown>;
  return typeof since === "number" && typeof seen === "number" && Number.isFinite(since) && Number.isFinite(seen) && since <= seen
    ? { since, seen } : null;
}

function read(): Record<string, Entry> {
  if (snapshot) return snapshot;
  const kept: Record<string, Entry> = {};
  try {
    const parsed = JSON.parse(storage()?.getItem(KEY) ?? "{}") as unknown;
    if (parsed && typeof parsed === "object") {
      for (const [server, value] of Object.entries(parsed as Record<string, unknown>).slice(0, MAX_SERVERS)) {
        const entry = entryOf(value);
        if (entry) kept[server] = entry;
      }
    }
  } catch {
    // Nothing known: each window finds out for itself.
  }
  snapshot = kept;
  return kept;
}

function write(next: Record<string, Entry>): void {
  snapshot = next;
  try {
    storage()?.setItem(KEY, JSON.stringify(next));
  } catch {
    // Kept for this window only.
  }
  for (const listener of [...listeners]) listener();
}

/** Notes `server` found not answering at `now`: its time away begins then unless it goes on. */
export function noteServerAwayAt(server: string, now = Date.now()): void {
  if (!server) return;
  const all = read();
  const known = all[server];
  if (known && now - known.seen <= GOES_ON_MS) {
    if (now - known.seen < SEEN_AGAIN_MS) return;
    write({ ...all, [server]: { since: known.since, seen: now } });
    return;
  }
  const kept = Object.entries(all).filter(([name, entry]) => name !== server && now - entry.seen <= GOES_ON_MS);
  write({ ...Object.fromEntries(kept.slice(-(MAX_SERVERS - 1))), [server]: { since: now, seen: now } });
}

/** Notes `server` answering: its time away, if any, is over. */
export function noteServerAnsweredAt(server: string): void {
  const all = read();
  if (!server || !all[server]) return;
  const rest = { ...all };
  delete rest[server];
  write(rest);
}

/** Since when `server` hasn't answered, as wall-clock ms, while that goes on; null otherwise. */
export function serverAwaySince(server: string, now = Date.now()): number | null {
  const entry = read()[server];
  return entry && now - entry.seen <= GOES_ON_MS ? entry.since : null;
}

/** Hears what is known of servers away change, here or in another window. */
export function subscribeServersAway(listener: () => void): () => void {
  listeners.add(listener);
  if (!followingOtherWindows && typeof window !== "undefined") {
    followingOtherWindows = true;
    window.addEventListener("storage", (event) => {
      if (event.key !== KEY && event.key !== null) return;
      snapshot = null;
      for (const each of [...listeners]) each();
    });
  }
  return () => { listeners.delete(listener); };
}

/** Whether `server` is known not to answer now (serverAwaySince), drawn again as that changes. */
export function useServerKnownAway(server: string): boolean {
  return useSyncExternalStore(subscribeServersAway, () => serverAwaySince(server) !== null, () => false);
}
