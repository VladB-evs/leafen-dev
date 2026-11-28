import { api, LeafenApiError } from "@/api";
import { accessRequestErrorCodes, type AccessRequestPageInput } from "@/accessRequestWire.generated";
import type { Session } from "@/types";

/** How asking for something went, as the screen tells it. */
export type AccessRequestOutcome = "requested" | "not-allowed" | "not-found" | "failed";

function accessRequestOutcomeOf(error: unknown): AccessRequestOutcome {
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
): Promise<AccessRequestOutcome | Own> {
  try {
    await api.requestPageAccess(session, pageId, role);
    return "requested";
  } catch (error) {
    return refused?.(error) ?? accessRequestOutcomeOf(error);
  }
}
