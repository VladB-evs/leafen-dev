import { useSyncExternalStore } from "react";
import { api } from "@/api";
import type { Session } from "@/types";
import { provenAt } from "./addressProof";
import { deviceValuesFragment } from "./browserStorage";
import { dataEpochFor } from "./dataEpoch";
import { readUnsyncedDeviceChangeCount } from "./deviceSignOutData";
import { sendKeptPageText } from "./keptPageTextSend";
import { pagesWithKeptChangesNow } from "./pageTextBehindKeptChanges";
import { noteServerMovedTo, serverPath } from "./serverOrigin";
import { answeringServer, typedServerAddress } from "./typedServerAddress";

// A tab whose address no longer reaches Leafen (addressNotLeafen.ts: a quick
// tunnel's, which changes each time Leafen starts again) goes on at the
// server's new address once its person enters it (2026-12-02: edits typed
// in such a tab stayed in its browser's storage for that address, which the
// new address — another origin — can't read, and a member with no mail or
// passkey had no way back in). The address is checked first: its data's
// epoch (dataEpoch.ts) must be the one this account's copies are of, where
// the device knows one, and it must show it is the server that made this
// tab's sign-in by what no other server can do (addressProof.ts) — the epoch
// is public, so any address can answer with it — and the tab's sign-in goes
// nowhere else. Then the tab's requests and live connections go there (serverOrigin.ts
// noteServerMovedTo; the server opens connections from its earlier
// addresses), what the tab keeps — queued changes and page text — goes as
// it does whenever the server answers again, and once nothing is left the
// tab opens the same page there, signed in with a one-time device code made
// there, as the proper address's band does (ProperAddressOffer.tsx), with how
// this browser shows the app (browserStorage.ts deviceValuesFragment).

export type AddressCarryStage = "checking" | "sending" | "opening";
export type AddressCarryFailure = "address" | "not-leafen" | "plain" | "other-server" | "unproven" | "unsent" | "failed";
export type AddressCarryState = { stage: AddressCarryStage | null; failure: AddressCarryFailure | null; origin: string };

// How long what the tab keeps may take to reach the new address, looked at this often.
const SEND_WAIT_MS = 120_000;
const SEND_LOOK_MS = 1_500;
const ASK_MS = 10_000;

let state: AddressCarryState = { stage: null, failure: null, origin: "" };
const listeners = new Set<() => void>();

function tell(next: AddressCarryState) {
  state = next;
  for (const listener of [...listeners]) listener();
}

/** Follows the carry under way (or failed) in this tab. */
export function useAddressCarry(): AddressCarryState {
  return useSyncExternalStore((listener) => {
    listeners.add(listener);
    return () => { listeners.delete(listener); };
  }, () => state, () => state);
}

// What this tab keeps that the server doesn't have: pages with queued changes, and page text; one
// that can't be read now (another tab holds the queue) counts as kept.
async function keptHere(session: Session): Promise<number> {
  const queued = await pagesWithKeptChangesNow();
  return (queued === "every" ? 1 : queued.size) + await readUnsyncedDeviceChangeCount(session).catch(() => 1);
}

const wait = (ms: number) => new Promise<void>((resolve) => { window.setTimeout(resolve, ms); });

/** Carries this tab to the server's new address, as above. */
export async function carryToAddress(session: Session, entered: string): Promise<void> {
  if (state.stage) return;
  // Read as every field that takes a server's address reads one — a link at
  // it too; without a scheme, https and then http (2026-12-02: a plain
  // server's "127.0.0.1:19030" was asked over https alone and "didn't answer").
  const { origins } = typedServerAddress(entered);
  if (origins.length === 0) {
    tell({ stage: null, failure: "address", origin: "" });
    return;
  }
  tell({ stage: "checking", failure: null, origin: origins[0] ?? "" });
  const found = await answeringServer(origins, ASK_MS);
  if (!("origin" in found) || !found.dataEpoch) {
    // A plain address this page can't reach says so (plainAddress.ts), rather than that Leafen doesn't answer.
    tell({ stage: null, failure: "failure" in found && found.failure === "plain" ? "plain" : "not-leafen", origin: origins[0] ?? "" });
    return;
  }
  const { origin, dataEpoch: epoch } = found;
  const kept = dataEpochFor(session.user.id);
  if (kept && kept !== epoch) {
    tell({ stage: null, failure: "other-server", origin });
    return;
  }
  if (!await provenAt(origin, session)) {
    tell({ stage: null, failure: "unproven", origin });
    return;
  }
  tell({ stage: "sending", failure: null, origin });
  noteServerMovedTo(origin);
  try {
    // Asked there, the server answers again and what waits here goes (useNativeSyncStatus.ts).
    await fetch(serverPath("/api/leafen/v1/health"), { cache: "no-store", credentials: "omit" }).catch(() => undefined);
    const until = Date.now() + SEND_WAIT_MS;
    for (;;) {
      sendKeptPageText(session);
      if (await keptHere(session) === 0) break;
      if (Date.now() > until) {
        tell({ stage: null, failure: "unsent", origin });
        return;
      }
      await wait(SEND_LOOK_MS);
    }
    tell({ stage: "opening", failure: null, origin });
    const code = await api.createDeviceCode(session);
    const here = `${window.location.pathname}${window.location.search}`;
    const device = deviceValuesFragment();
    window.location.assign(`${origin}/device/${encodeURIComponent(code.code)}?next=${encodeURIComponent(here)}${device ? `#${device}` : ""}`);
  } catch {
    tell({ stage: null, failure: "failed", origin });
  }
}
