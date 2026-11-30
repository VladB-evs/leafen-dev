/**
 * A row's sub-pages and databases in their body order (bodyOrderedChildren)
 * with the page's links to pages among them, each where the server places it:
 * after the sub-page, and after the database between them, that come before it
 * in the body. Links whose place isn't listed go last; those sharing a place
 * keep the body's order.
 */
type Placed = { kind: "page"; id: string } | { kind: "database"; database: { containerId: string } };

export function withPageLinks<Child extends Placed, Link extends { blockId: string; afterPageId?: string; afterContainerId?: string }>(
  ordered: readonly Child[], links: readonly Link[],
): Array<Child | { kind: "link"; link: Link }> {
  if (links.length === 0) return [...ordered];
  const shown = new Set<string>();
  const result: Array<Child | { kind: "link"; link: Link }> = [];
  const at = (pageId: string, containerId: string) => {
    for (const link of links) {
      if (shown.has(link.blockId) || (link.afterContainerId ?? "") !== containerId) continue;
      if (!containerId && (link.afterPageId ?? "") !== pageId) continue;
      shown.add(link.blockId);
      result.push({ kind: "link", link });
    }
  };
  at("", "");
  for (const child of ordered) {
    result.push(child);
    if (child.kind === "page") at(child.id, "");
    else at("", child.database.containerId);
  }
  for (const link of links) if (!shown.has(link.blockId)) result.push({ kind: "link", link });
  return result;
}
