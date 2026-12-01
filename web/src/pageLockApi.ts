import { request } from "./apiTransport";
import type { LockForMeEnding } from "./lib/lockForMeShownFirst";
import type { Session } from "./types";

/**
 * Whether a page is locked, and whether this person unlocked it for
 * themselves and when that unlock was made; a database item's page says it is
 * one, whose own route locks it for them again.
 */
export type PageLockState = { locked: boolean; unlockedForMe: boolean; unlockedAt?: number; databaseRow?: boolean };

/** The page lock endpoints: reading a page's lock and unlocking it for oneself. */
export function createPageLockApi() {
  return {
    pageLock: (session: Session, pageId: string, options: { signal?: AbortSignal } = {}) => request<PageLockState>(
      `/pages/${encodeURIComponent(pageId)}/lock`,
      { signal: options.signal },
      session,
    ),
    /** Locking again with `ending` ends only the unlock it names, by when it was made (page_unlock_for_me.go). */
    setPageLockForMe: (session: Session, pageId: string, unlocked: boolean, ending: LockForMeEnding = {}) => request<PageLockState>(
      `/pages/${encodeURIComponent(pageId)}/lock/me`,
      { method: "PUT", body: JSON.stringify({ unlocked, ...(unlocked ? {} : ending) }) },
      session,
    ),
  };
}
