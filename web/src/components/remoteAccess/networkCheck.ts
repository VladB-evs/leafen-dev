import { useEffect, useRef } from "react";
import { request } from "@/apiTransport";
import { serverScopedName } from "@/lib/serverOrigin";
import type { Session } from "@/types";
import type { ServerReach } from "./remoteAddressPrompt";

/** How long the address step says it checks the network while in sight, at most, in ms. */
export const NETWORK_CHECK_SEEN_MS = 15_000;

/**
 * The address step's check as it opens (RemoteAddressChoice): the address's
 * state (GET /admin/tunnel), then — where `status` says the network decides
 * the layout — the server's measure of its network, once the screen is in
 * sight: a browser's tab behind measures when it is shown. A window in sight
 * but not focused measures too: the app's window beside another app, or one
 * driven without being brought forward, waited for a focus that never came
 * and said "Checking the network…" for over a minute on a NAS's first setup.
 * Seen for NETWORK_CHECK_SEEN_MS with no answer — a server or a connection
 * that doesn't answer — the check ends cut, and the step offers its choices
 * saying so; "나중에" is there throughout.
 */
export function useNetworkCheck<S>(session: Session, handlers: {
  /** The address's state, or null where it couldn't be read; true where the measure decides the layout. */
  status: (next: S | null) => boolean;
  /** The measure (null where it failed or was cut), and whether the check was cut for taking too long. */
  ended: (reach: ServerReach | null, cut: boolean) => void;
}): void {
  const latest = useRef(handlers);
  latest.current = handlers;
  useEffect(() => {
    const stop = new AbortController();
    let limit = 0;
    let stopWaiting = () => {};
    const finish = () => {
      window.clearTimeout(limit);
      document.removeEventListener("visibilitychange", armLimit);
      stopWaiting();
      stop.abort();
    };
    const end = (reach: ServerReach | null, cut: boolean) => {
      if (stop.signal.aborted) return;
      finish();
      latest.current.ended(reach, cut);
    };
    // The limit runs from when the step is first in sight.
    function armLimit() {
      if (limit || document.visibilityState !== "visible") return;
      limit = window.setTimeout(() => end(null, true), NETWORK_CHECK_SEEN_MS);
    }
    armLimit();
    document.addEventListener("visibilitychange", armLimit);
    void (async () => {
      const next = await request<S>("/admin/tunnel", { method: "GET", signal: stop.signal }, session).catch(() => null);
      if (stop.signal.aborted) return;
      if (!latest.current.status(next)) {
        finish();
        return;
      }
      if (document.visibilityState !== "visible") {
        await new Promise<void>((shown) => {
          const look = () => {
            if (document.visibilityState !== "visible") return;
            stopWaiting();
            shown();
          };
          document.addEventListener("visibilitychange", look);
          stopWaiting = () => document.removeEventListener("visibilitychange", look);
        });
        if (stop.signal.aborted) return;
      }
      end(await measureOneTabAtATime(session, stop.signal), false);
    })();
    return finish;
  }, [session]);
}

// The server measures for up to six seconds and holds its asker meanwhile,
// then answers that minute's measure at once: the person's tabs ask one at a
// time, so tabs opened together — the app's starting behind the shown one
// are in sight as they start — don't hold every connection a web view keeps
// to the server for those seconds.
async function measureOneTabAtATime(session: Session, signal: AbortSignal): Promise<ServerReach | null> {
  const ask = () => request<ServerReach>("/admin/tunnel/reach", { method: "GET", signal }, session).catch(() => null);
  const locks = typeof navigator === "undefined" ? undefined : navigator.locks;
  if (!locks) return ask();
  try {
    return await locks.request(serverScopedName(`leafen:server-reach:${session.user.id}`), { signal }, ask);
  } catch {
    return null;
  }
}
