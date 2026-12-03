import type { Session } from "@/types";
import { heldSignIn } from "./authSessionStore";
import { dataEpochFor } from "./dataEpoch";

// A socket's sign-in goes in a WebSocket subprotocol the server agrees to
// ("leafen", then "leafen.token.<token>"; socket_sign_in.go), never in the
// socket's address: a browser writes the address of a connection that drops
// in its console, and proxies and access logs keep it whole, while a sign-in
// lasts long. The server answers "leafen" alone.
const SOCKET_PROTOCOL = "leafen";
const SOCKET_TOKEN_PROTOCOL = `${SOCKET_PROTOCOL}.token.`;

/**
 * The subprotocols a socket opens with for a sign-in, its token read as each connection opens: a sign-in's token
 * changes as it is used, and the server stops taking the one before a short while after the newer one is used, so a
 * connection opened again goes with the token held then, this tab's or another's, whatever drew the page since.
 */
export function socketProtocols(token: () => string): string[] {
  const protocols = [SOCKET_PROTOCOL, SOCKET_TOKEN_PROTOCOL];
  Object.defineProperty(protocols, 1, { enumerable: true, get: () => `${SOCKET_TOKEN_PROTOCOL}${token()}` });
  return protocols;
}

/** A room connection's sign-in: the history its copy here is from in its address, its token in its subprotocols. */
export function roomSignIn(signIn: Session): { params: Record<string, string>; protocols: string[] } {
  const params: Record<string, string> = {};
  const epoch = dataEpochFor(signIn.user.id);
  if (epoch) params.epoch = epoch;
  return { params, protocols: socketProtocols(() => heldSignIn(signIn)?.token ?? signIn.token) };
}
