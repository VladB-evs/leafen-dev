import type { Session } from "@/types";
import { heldSignIn } from "./authSessionStore";
import { dataEpochFor } from "./dataEpoch";

/**
 * A room connection's parameters for a sign-in: its token, and the history its copy here is from. The token is read
 * as each connection opens: a sign-in's token changes as it is used, and the server stops taking the one before a
 * short while after the newer one is used, so a connection opened again goes with the token held then, this tab's
 * or another's, whatever drew the page since.
 */
export function roomParams(signIn: Session): Record<string, string> {
  const params: Record<string, string> = {};
  Object.defineProperty(params, "token", { enumerable: true, get: () => heldSignIn(signIn)?.token ?? signIn.token });
  const epoch = dataEpochFor(signIn.user.id);
  if (epoch) params.epoch = epoch;
  return params;
}
