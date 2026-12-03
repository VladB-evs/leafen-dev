import { request } from "@/apiTransport";
import { newId } from "@/lib/ids";
import type { Page, Session } from "@/types";

/** What turning a page into a teamspace answers: the new teamspace and the page at its top. */
export type PageTeamspaceConversion = {
  teamspaceId: string;
  page?: Page;
};

/**
 * Turns a teamspace's page into a teamspace of its own (the server's
 * teamspace_page_conversion.go): the teamspace made, its members added and
 * the page moved to its top in one change, or nothing. `name` names an
 * untitled page as the screen shows it; a titled one is named by its title.
 */
export function convertPageToTeamspace(session: Session, pageId: string, name: string | undefined, signal?: AbortSignal) {
  return request<PageTeamspaceConversion>(`/pages/${encodeURIComponent(pageId)}/teamspace-conversion`, {
    method: "POST",
    body: JSON.stringify({ requestId: newId(), ...(name ? { name } : {}) }),
    signal,
  }, session);
}
