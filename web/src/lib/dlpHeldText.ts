import type { WebsocketProvider } from "y-websocket";
import type * as Y from "yjs";
import { serverHoldsText } from "./serverTextLacks";
import type { Session } from "@/types";

// The server closes a page's connection with this when the organization's
// DLP policy refused text written in it (ygo_dlp_write_check.go).
export const DLP_REFUSED_CLOSE_CODE = 4451;

/** The start of the line that holds the refused term, as the close's reason carries it after "dlp:" (ygo_dlp_write_check.go); "" for none. */
export function dlpRefusedLine(reason: string | undefined) {
  return reason?.startsWith("dlp:") ? reason.slice(4) : "";
}

// How long after the person's last edit a held page offers its text again.
const OFFER_AGAIN_AFTER_EDIT_MS = 1_000;

type Hold = { cleared: (() => void) | null; stop: () => void };

// The held rooms, by their connection.
const holds = new WeakMap<WebsocketProvider, Hold>();

/**
 * Keeps text written here that the organization's DLP policy refused — its
 * room closed for it (ygo_dlp_write_check.go) — on the page as written,
 * unsent: the room stays closed, the page says why (`said`, which hands back
 * how to take that notice away), and after each edit, once the person
 * pauses, the room opens again and offers all that was written here since.
 * The server takes it once no block's text gains a term the policy blocks —
 * the person took the term out — and the notice goes once the server is seen
 * holding the page as it is here; refused again, the page stays held. Opened
 * again from the server's copy instead, the page lost what was typed after
 * the term, and what was typed while it opened landed after the cut line
 * (2026-12-02). While held, the page takes no one else's changes. `line`
 * is the start of the line that holds the term, which the notice names.
 */
export function holdDLPRefusedText(
  provider: WebsocketProvider,
  document: Y.Doc,
  pageId: string,
  session: () => Session,
  gone: () => boolean,
  said?: (document: Y.Doc, line: string) => () => void,
  line = "",
) {
  provider.disconnect();
  // Refused again after an edit, it says so again: a notice closed meanwhile
  // left only the page's offline mark.
  const held = holds.get(provider);
  if (held) {
    held.cleared = said?.(document, line) ?? held.cleared;
    return;
  }
  let offer = 0;
  const hold: Hold = { cleared: said?.(document, line) ?? null, stop: () => undefined };
  const release = () => {
    hold.stop();
    holds.delete(provider);
    hold.cleared?.();
  };
  // Whether the server took the page as it is here; asked once its room is
  // in step again, and after an edit while it is.
  const look = () => {
    void serverHoldsText(session(), pageId, document).then((held) => {
      if (held && !gone() && holds.get(provider) === hold && provider.wsconnected) release();
    }, () => undefined);
  };
  const edited = (_update: Uint8Array, origin: unknown) => {
    if (origin === provider) return;
    window.clearTimeout(offer);
    offer = window.setTimeout(() => {
      if (gone()) return release();
      if (provider.wsconnected) look();
      else provider.connect();
    }, OFFER_AGAIN_AFTER_EDIT_MS);
  };
  const synced = (inStep: boolean) => {
    if (gone()) release();
    else if (inStep) look();
  };
  hold.stop = () => {
    window.clearTimeout(offer);
    document.off("update", edited);
    document.off("destroy", release);
    provider.off("sync", synced);
  };
  document.on("update", edited);
  // The page let go, its notice goes with it; its copy here keeps the text.
  document.on("destroy", release);
  provider.on("sync", synced);
  holds.set(provider, hold);
}
