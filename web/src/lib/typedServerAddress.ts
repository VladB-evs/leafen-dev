import { plainAddressRefused } from "@/lib/plainAddress";
import { serverProfileId } from "@/lib/profileRegistry";

// The one way a field reads a Leafen server's address someone typed, pasted
// or scanned (2026-10-26: "계정 추가" refused "127.0.0.1:18961", which the
// first install takes, and the copy from another instance read
// "leafen.example.com" as a path on this server).

/**
 * What every field that takes a server's address says of text it can't read
 * as one (typedServerAddress finds no origin in it): the same words in each,
 * rather than that Leafen doesn't answer at an address no server can have.
 */
export const UNREADABLE_SERVER_ADDRESS = "common:serverAddressUnreadable";

/** typedLeafenOrigin's refusal of text it can't read as a server's address (UNREADABLE_SERVER_ADDRESS). */
export class UnreadableServerAddress extends Error {}

/**
 * The server's possible origins and the page an invite or setup link names: an
 * address without a scheme is tried over https, then http (a server on the
 * same network often has no certificate). Text that can't be one — nothing,
 * or a host no server can have (serverProfileId.ts) — has no origin.
 */
export function typedServerAddress(typed: string): { origins: string[]; path: string } {
  const text = typed.trim();
  const schemed = /^[a-z][a-z0-9+.-]*:\/\//iu.test(text);
  const tries = schemed ? [text] : [`https://${text}`, `http://${text}`];
  const origins = tries.map(serverProfileId).filter(Boolean);
  if (origins.length === 0) return { origins: [], path: "" };
  const url = new URL(tries[0]);
  // A setup link's one-time code goes after "#code=" and comes along
  // (2026-11-07: the app's "연결" opened the setup with its code field empty).
  const path = url.pathname !== "/" || url.search || url.hash ? `${url.pathname}${url.search}${url.hash}` : "";
  return { origins, path };
}

/** The data's epoch a Leafen server at the origin answers with ("" for none), or null where none answers. */
async function leafenEpochAt(origin: string, waitMs?: number): Promise<string | null> {
  try {
    const response = await fetch(new URL("/api/leafen/v1/health", origin), {
      cache: "no-store", ...(waitMs ? { signal: AbortSignal.timeout(waitMs) } : {}),
    });
    if (!response.ok) return null;
    const health = await response.json() as { status?: unknown; collaboration?: unknown; dataEpoch?: unknown };
    if (health.status !== "ok" || health.collaboration !== "ygo") return null;
    return typeof health.dataEpoch === "string" ? health.dataEpoch : "";
  } catch {
    return null;
  }
}

/**
 * The first of the origins a Leafen server answers at, with the data's epoch
 * it answers with (dataEpoch.ts), or why none does: "plain" where the only
 * ones left are plain addresses this app can't reach. Each is given waitMs
 * to answer, where one is named.
 */
export async function answeringServer(origins: readonly string[], waitMs?: number): Promise<
  { origin: string; dataEpoch: string } | { failure: "plain" | "none" }
> {
  let refused = false;
  for (const candidate of origins) {
    // A plain address this app can't reach isn't asked: it says so instead of "no server answers".
    if (plainAddressRefused(candidate)) {
      refused = true;
      continue;
    }
    const dataEpoch = await leafenEpochAt(candidate, waitMs);
    if (dataEpoch !== null) return { origin: candidate, dataEpoch };
  }
  return { failure: refused ? "plain" : "none" };
}

/**
 * The origin a typed address leads to: the first that answers as Leafen,
 * else the first it could be (whose own check then says why it fails). Text
 * that can't be an address is refused (UnreadableServerAddress): read as a
 * path, it named this very server.
 */
export async function typedLeafenOrigin(typed: string): Promise<string> {
  const { origins } = typedServerAddress(typed);
  if (origins.length === 0) throw new UnreadableServerAddress(typed.trim());
  const found = await answeringServer(origins);
  return "origin" in found ? found.origin : origins[0] ?? "";
}
