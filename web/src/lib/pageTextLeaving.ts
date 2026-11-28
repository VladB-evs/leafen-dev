import { bytesToBase64 } from "./collaborationCrdtCodec";
import { localEncryptionMode } from "./localLock";
import { serverScopedName } from "./serverOrigin";
import { appendYgoRecoveryUpdate, replayYgoRecoveryUpdates as replayKeptCopy } from "./ygoRecoveryLog";

/*
 * A page's own text this tab wrote and hadn't put in the page's copy here
 * (ygoRecoveryLog.ts) as the page went — held behind the block changes
 * made before it (textBehindBlockChanges.ts), or collected for the copy's
 * next write (collaborationRecovery.ts) — has no time for the copy's store,
 * which writes only after the page is gone. It is written down at once, as
 * a page's changes are as it goes (nativePageMutationLeaving.ts), and put in
 * the copy, as this device's own text, before the copy is next read: the
 * page opens with it, and the room takes it behind the page's changes kept
 * here (pageTextBehindKeptChanges.ts), as text a tab closed offline left.
 * Written down and in the copy too, it is the same text twice, which the
 * page takes once. (A line typed after Enter, the page reloaded at once, was
 * gone 3 times in 8: its block came back empty.) Under the passphrase lock
 * nothing is written down as it is: such text waits for the copy, as before.
 */

// The most a page's text written down as it goes carries, in characters.
const WRITTEN_DOWN_MOST = 256 * 1024;

type WrittenDown = Record<string, string[]>;

const storageName = (userId: string) => serverScopedName(`leafen:leaving-page-text:${userId}`);

function readWrittenDown(userId: string): WrittenDown {
  try {
    const parsed: unknown = JSON.parse(localStorage.getItem(storageName(userId)) ?? "{}");
    return parsed && typeof parsed === "object" && !Array.isArray(parsed) ? parsed as WrittenDown : {};
  } catch {
    return {};
  }
}

function bytesOf(text: string): Uint8Array {
  const binary = atob(text);
  const bytes = new Uint8Array(binary.length);
  for (let index = 0; index < binary.length; index += 1) bytes[index] = binary.charCodeAt(index);
  return bytes;
}

/** Writes down a page's own text as the page goes, at once; false when it can't be (too much, the lock, no storage). */
export function writeDownPageText(userId: string, pageId: string, update: Uint8Array): boolean {
  if (typeof localStorage === "undefined" || localEncryptionMode() === "passphrase") return false;
  try {
    const written = readWrittenDown(userId);
    const raw = JSON.stringify({ ...written, [pageId]: [...(written[pageId] ?? []), bytesToBase64(update)] });
    if (raw.length > WRITTEN_DOWN_MOST) return false;
    localStorage.setItem(storageName(userId), raw);
    return true;
  } catch {
    return false;
  }
}

const moving = new Map<string, Promise<void>>();

// Puts what was written down for the page into its copy, then takes it off
// the list: what another tab wrote down meanwhile stays for the next read.
function keepWrittenDown(userId: string, pageId: string): Promise<void> {
  const name = JSON.stringify([userId, pageId]);
  const running = moving.get(name);
  if (running) return running;
  const move = (async () => {
    if (typeof localStorage === "undefined") return;
    const texts = readWrittenDown(userId)[pageId];
    if (!texts?.length) return;
    for (const text of texts) await appendYgoRecoveryUpdate(userId, pageId, bytesOf(text), true);
    const now = readWrittenDown(userId);
    const left = (now[pageId] ?? []).filter((text) => !texts.includes(text));
    if (left.length) now[pageId] = left;
    else delete now[pageId];
    if (Object.keys(now).length) localStorage.setItem(storageName(userId), JSON.stringify(now));
    else localStorage.removeItem(storageName(userId));
  })().catch(() => undefined).finally(() => { moving.delete(name); });
  moving.set(name, move);
  return move;
}

/** Puts the text written down for each of an account's pages into its copy here. */
export async function keepWrittenDownPageTexts(userId: string): Promise<void> {
  if (typeof localStorage === "undefined") return;
  await Promise.all(Object.keys(readWrittenDown(userId)).map((pageId) => keepWrittenDown(userId, pageId)));
}

/** Reads a page's copy here (ygoRecoveryLog.ts), with the text written down as it last went put in it first. */
export async function replayYgoRecoveryUpdates(userId: string, pageId: string, apply: (update: Uint8Array) => void): Promise<void> {
  await keepWrittenDown(userId, pageId);
  return replayKeptCopy(userId, pageId, apply);
}

/** Forgets the text written down for an account, as its page copies are forgotten (signed out). */
export function forgetWrittenDownPageText(userId: string) {
  try {
    localStorage.removeItem(storageName(userId));
  } catch {
    // Nothing was written down then.
  }
}
