import { useEffect, useState } from "react";
import { publicMutationService } from "@/lib/publicMutationService";
import type { Session } from "@/types";

/**
 * Whether the form's page may be put on the web: false while its
 * organization keeps publishing off — its DLP policy's "Block public web
 * sharing" or its sharing security's switch — or its teamspace does, the
 * page's share window's own answer (publishingAllowed). A web form is then
 * refused and not served, so "양식 공유" says so as the page's share window
 * does, and offers the web no more. Allowed until the answer comes, and
 * where it can't be read: the server refuses the change anyway.
 */
export function useFormPublishing(session: Session | null, pageId: string) {
  const [allowed, setAllowed] = useState(true);
  useEffect(() => {
    if (!session || !pageId) return;
    const controller = new AbortController();
    publicMutationService.summary(session, pageId, controller.signal)
      .then(({ state }) => { if (!controller.signal.aborted) setAllowed(state.publishingAllowed !== false); })
      .catch(() => undefined);
    return () => controller.abort();
  }, [session, pageId]);
  return allowed;
}
