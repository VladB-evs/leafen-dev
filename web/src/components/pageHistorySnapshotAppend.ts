import type { PageHistorySnapshotResponse } from "@/pageHistoryWire.generated";

/**
 * A version's preview read on a page of its blocks at a time: the next
 * page's blocks after those read so far, and the version's databases and the
 * rows their relations name — names and icons — as its first page gave them.
 */
export function appendPageHistorySnapshot(
  current: PageHistorySnapshotResponse,
  next: PageHistorySnapshotResponse,
): PageHistorySnapshotResponse {
  if (
    current.pageId !== next.pageId
    || current.versionId !== next.versionId
    || current.snapshotFrontier !== next.snapshotFrontier
    || current.revision !== next.revision
  ) throw new Error("Page history preview continuation changed authority.");
  const { databases, relationRowTitles, relationRowIcons } = current;
  return { ...next, blocks: [...current.blocks, ...next.blocks], databases, relationRowTitles, relationRowIcons };
}
