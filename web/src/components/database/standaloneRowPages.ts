import { useMemo } from "react";
import type { GraphProperty } from "@/contentGraph";
import type { DatabaseRowPageSnapshot } from "@/databaseRowPageWire.generated";
import type { PropertyValueSchemaReadOwner } from "@/lib/propertyValueReadModel";
import type { Page } from "@/lib/types";
import { galleryPresentationProperty } from "./galleryViewModel";
import { formulaRelatedSources } from "./formulaRelatedSources";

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

/**
 * What a value drawn as it is (PropValue: a locked page's, one its reader
 * only views, the layout builder's preview) asks of a row page read away from
 * its database, as a rollup's cell asks it where it is edited
 * (PropertyComputedCells): a rollup's databases with their rows and values,
 * and a formula's whose pages it reads; a
 * relation's names come with the row's read. Without it a locked page's rollup read empty
 * where an open one's read its sum (2026-11-30, peeked over a page that holds
 * no view of its database, and opened at its own address).
 */
export function useStandaloneSchemaReadOwner(properties: readonly GraphProperty[],
  related: { load: () => void }): PropertyValueSchemaReadOwner {
  const { load } = related;
  return useMemo(() => {
    const rolledUp = new Set(properties.flatMap((rollup) => {
      const relation = rollup.type === "rollup" ? properties.find(({ id }) => id === rollup.config.rollupRelationPropertyId) : undefined;
      const target = relation?.config.relationDatabaseId ?? relation?.dataSourceId;
      return typeof target === "string" && target ? [target] : [];
    }));
    // And those whose pages a formula reads, as a rollup's (formulaRelatedSources.ts).
    const own = properties.map(galleryPresentationProperty);
    for (const formula of own) if (formula.type === "formula") for (const id of formulaRelatedSources(formula, own)) rolledUp.add(id);
    return Object.freeze({
      request: (databaseIds: readonly (string | undefined)[]) => {
        if (databaseIds.some((id) => id && rolledUp.has(id))) load();
        return false;
      },
      retire: () => {},
    });
  }, [load, properties]);
}
