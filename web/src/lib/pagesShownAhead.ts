import type { Bootstrap, Page } from "@/types";

/**
 * Pages shown here as they will be once the server has taken a change in
 * several steps — a page made as a full-page database, an inline database
 * turned into one, a page carried to another page by its block moving there
 * (pagesCarriedAhead.ts) — as a page list read meanwhile shows them: the list
 * read between the steps (the workspace's change probe reads it once the
 * server made the page) showed the new page as the empty page the server
 * held, "새 페이지" with a page's icon, until its last step (2026-11-13, NAS
 * condition: a turned database's block flickered for half a second), and a
 * line put in another page with "페이지 위치:" under the page it was turned
 * in, its link's card naming that page (2026-11-29). Its ⌘Z lists such a
 * page in the trash, where it goes as it turns back into the line.
 * Each holds until `until` settles; the list read after it is the server's.
 */
// `page`: one the server doesn't list yet — a line put in another page as a
// page there, which the move makes — listed as this meanwhile, under its
// parent while that is listed (2026-11-30: made by the move's job, it was
// listed nowhere between the page's list read at the press and the move's end).
type ShownAhead = Partial<Pick<Page, "kind" | "title" | "parentId" | "position" | "teamspaceId" | "inTrash">> & { page?: Page };
const shownAhead = new Map<string, ShownAhead[]>();

/** Shows `pageId` as `shown` in the page lists read until `until` settles. */
export function showPageAhead(pageId: string, shown: ShownAhead, until: Promise<unknown>) {
  shownAhead.set(pageId, [...shownAhead.get(pageId) ?? [], shown]);
  const done = () => {
    const left = (shownAhead.get(pageId) ?? []).filter((held) => held !== shown);
    if (left.length) shownAhead.set(pageId, left); else shownAhead.delete(pageId);
  };
  void until.then(done, done);
}

/** A page list read from the server, or as shown here, with the pages shown ahead as they show. */
export function withPagesShownAhead(list: Bootstrap): Bootstrap {
  if (!shownAhead.size) return list;
  const listed = new Set(list.pages.map(({ id }) => id));
  const unlisted = [...shownAhead.values()].flatMap((held) => held.flatMap(({ page }) => page ? [page] : []).slice(-1))
    .filter((page) => !listed.has(page.id) && listed.has(page.parentId));
  if (!unlisted.length && !list.pages.some(({ id }) => shownAhead.has(id))) return list;
  return { ...list, pages: [...list.pages, ...unlisted].map((page) => {
    const held = shownAhead.get(page.id);
    if (!held) return page;
    const shown: ShownAhead = Object.assign({}, ...held);
    delete shown.page;
    return { ...page, ...shown };
  }) };
}
