import { useSyncExternalStore } from "react";

/**
 * The code a request fails with when its answer came from something other
 * than Leafen at this address (answerIsNotLeafen): the app makes it, the
 * server never sends it.
 */
export const ADDRESS_NOT_LEAFEN_CODE = "LEAFEN_ADDRESS_NOT_LEAFEN";

/**
 * Whether a failed answer is another's than Leafen's at this address.
 * Leafen's own failed answers are JSON naming their code; a page of HTML or
 * text in their place — the front of a temporary tunnel address that has
 * gone (Cloudflare's 530 for a quick tunnel whose address changed as Leafen
 * started again), another site at the name — means the address doesn't
 * reach Leafen now. They read as the page missing and as the service
 * failing, wait a moment, before. A proxy's 502, 503 or 504 says instead
 * that the server behind it is away (apiTransport.ts statusSaysServerAway),
 * and an empty answer says nothing either way.
 */
export function answerIsNotLeafen(status: number, text: string): boolean {
  if ((status >= 200 && status < 300) || status === 0 || status === 502 || status === 503 || status === 504) return false;
  if (text.trim() === "") return false;
  try {
    JSON.parse(text);
    return false;
  } catch {
    return true;
  }
}

let notLeafen = false;
const listeners = new Set<() => void>();

function told(next: boolean) {
  if (notLeafen === next) return;
  notLeafen = next;
  for (const listener of [...listeners]) listener();
}

/** Notes an answer that wasn't Leafen's at this address, until Leafen answers again. */
export function noteAddressNotLeafen() {
  told(true);
}

/** Leafen answered at this address. */
export function noteLeafenAnswered() {
  told(false);
}

/** Whether this address last answered with something other than Leafen. */
export function addressNotLeafen(): boolean {
  return notLeafen;
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => { listeners.delete(listener); };
}

/** Follows whether this address answers with something other than Leafen (addressNotLeafen). */
export function useAddressNotLeafen(): boolean {
  return useSyncExternalStore(subscribe, addressNotLeafen, () => false);
}
