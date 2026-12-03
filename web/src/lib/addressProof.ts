import type { Session } from "@/types";
import { hmacSha256, randomBytes } from "./browserCrypto";

// Whether an address a tab was given is this tab's own server, before its
// sign-in goes there (addressCarry.ts). A value anyone can read there — the
// data's epoch the server answers /health with — proves nothing: any address
// can answer with the real one. Only the server that made this tab's sign-in
// can sign its claims again, with a key no one else holds, so the tab sends
// the claims alone, never the signature that signs it in, with a fresh
// question and the address it asks at; the server answers with the question
// keyed by that signature, and only for an address of its own
// (server_address_proof.go), so an address that hands the question on to the
// server gets an answer for the server's address, not its own.

const PROOF_CONTEXT = "leafen-address-proof/1";
const ASK_MS = 10_000;

function base64url(bytes: Uint8Array): string {
  return btoa(String.fromCharCode(...bytes)).replace(/\+/gu, "-").replace(/\//gu, "_").replace(/=+$/u, "");
}

function base64urlBytes(text: string): Uint8Array | null {
  try {
    return Uint8Array.from(atob(text.replace(/-/gu, "+").replace(/_/gu, "/")), (character) => character.charCodeAt(0));
  } catch {
    return null;
  }
}

/** Whether the server answering at an origin shows it made this tab's sign-in. */
export async function provenAt(origin: string, session: Session): Promise<boolean> {
  const [header, payload, signed, ...rest] = session.token.split(".");
  const signature = signed ? base64urlBytes(signed) : null;
  if (!header || !payload || !signature?.length || rest.length) return false;
  const nonce = base64url(randomBytes(24));
  try {
    const answer = await fetch(new URL("/api/leafen/v1/auth/address-proof", origin), {
      method: "POST", cache: "no-store", credentials: "omit", signal: AbortSignal.timeout(ASK_MS),
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ claims: `${header}.${payload}`, nonce, origin }),
    });
    if (!answer.ok) return false;
    const body = await answer.json() as { proof?: unknown };
    const expected = await hmacSha256(signature, new TextEncoder().encode(`${PROOF_CONTEXT}\n${origin}\n${nonce}`));
    return typeof body.proof === "string" && body.proof === base64url(expected);
  } catch {
    return false;
  }
}
