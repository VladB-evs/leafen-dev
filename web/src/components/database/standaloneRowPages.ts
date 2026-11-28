import type { DatabaseRowPageSnapshot } from "@/databaseRowPageWire.generated";
import type { Page } from "@/lib/types";

/**
 * The pages a row page opened at its own address reads its values with, as a
 * view of its database holds them: the rows its relations name, each a page
 * of the database the read names it in, so what lists a database's pages
 * finds them there as from its view; those its database's page was read for
 * since (`read`); and the page itself as it is now. A template's page is not
 * one of its database's pages.
 */
export function standaloneRowPages(snapshot: DatabaseRowPageSnapshot, row: Page | null, read: Record<string, Page>): Record<string, Page> {
  const pages: Record<string, Page> = {};
  for (const page of snapshot.relatedPages ?? []) {
    pages[page.id] = {
      id: page.id, workspaceId: snapshot.workspaceId, kind: "page", parentType: "database", parentId: page.dataSourceId || undefined,
      title: page.title, icon: page.icon, iconType: (page.iconType || "none") as Page["iconType"], untitledName: page.untitledName,
      inTrash: false, position: 0,
    };
  }
  Object.assign(pages, read);
  // Called, untitled, after its database's default template, as a relation naming it calls it.
  if (row && !snapshot.template) pages[row.id] = { ...row, untitledName: row.untitledName ?? snapshot.untitledName };
  return pages;
}
