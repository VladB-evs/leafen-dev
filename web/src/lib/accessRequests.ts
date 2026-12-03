import { api, LeafenApiError } from "@/api";
import { accessRequestErrorCodes, type AccessRequestPageInput } from "@/accessRequestWire.generated";
import type { Session } from "@/types";
import { heldRefusalReason } from "@/lib/productErrorHeldMeaning";

/**
 * A request refused till someone acts — what it asks for in the trash or
 * locked, a server restored since this device's copies — in the words every
 * screen says that with (productErrorHeldMeaning.ts), not as a failure.
 */
export type AccessRequestHeld = { held: string };

/** How asking for something went, as the screen tells it. */
export type AccessRequestOutcome = "requested" | "not-allowed" | "not-found" | "failed" | AccessRequestHeld;

/** An outcome's kind, for a screen's mark: "held" for a held refusal. */
export function accessRequestKind<Kind extends string>(outcome: Kind | AccessRequestHeld): Kind | "held" {
  return typeof outcome === "string" ? outcome : "held";
}

/** What an outcome says: a held refusal its own words, any other what `say` gives its kind. */
export function accessRequestWords<Kind extends string>(outcome: Kind | AccessRequestHeld, say: (kind: Kind) => string): string {
  return typeof outcome === "string" ? say(outcome) : outcome.held;
}

function accessRequestOutcomeOf(error: unknown): AccessRequestOutcome {
  const held = heldRefusalReason(error);
  if (held) return { held };
  if (!(error instanceof LeafenApiError)) return "failed";
  if (error.code === accessRequestErrorCodes.notAllowed) return "not-allowed";
  if (error.code === accessRequestErrorCodes.notFound) return "not-found";
  return "failed";
}

/**
 * Asks the people with full access to a page for access to it. `refused`
 * names a refusal of the caller's own first (a wait the server asks for).
 */
export async function requestPageAccess<Own extends string = never>(
  session: Session, pageId: string, role: AccessRequestPageInput["role"] = "view", refused?: (error: unknown) => Own | undefined,
): Promise<AccessRequestOutcome | NoInfer<Own>> {
  try {
    await api.requestPageAccess(session, pageId, role);
    return "requested";
  } catch (error) {
    return refused?.(error) ?? accessRequestOutcomeOf(error);
  }
}
