import { useEffect, useMemo, useState } from "react";
import { pageHistoryAuthorKey, pageHistoryAuthorShown, type PageHistoryGroup } from "@/lib/pageHistoryGroups";
import { pageHistoryMarkKey, pageHistoryMarkMakers, type PageHistoryMarked, type PageHistoryMarkMakers } from "@/lib/pageHistoryMakers";
import { pagePresenceColor } from "@/lib/pagePresenceModel";
import type { PageHistoryService } from "@/lib/pageHistoryService";
import { pageHistoryDisplacedBlocks, pageHistoryMovedBlocks } from "@/lib/pageHistoryMoves";
import type { PageHistoryComparedVersion } from "@/lib/pageHistoryChanges";
import type { PageHistoryActorProfile, PageHistoryChange, PageHistorySnapshotResponse } from "@/pageHistoryWire.generated";

/** How a preview marks an entry's changes: each thing's color and who its chip names. */
export type PageHistoryMarks = {
  /** A thing's color, its last changer's; without one, the entry's latest maker's. */
  color: (marked?: PageHistoryMarked) => string | undefined;
  author: (marked: PageHistoryMarked) => { userId: string; name: string; avatar?: string; bot?: boolean; time: string } | undefined;
};

/**
 * Who made what in the chosen entry, read when more than one maker changed it
 * (an entry by one maker marks all in theirs), and which blocks it moved, read
 * when its preview and the version it is compared with place blocks apart.
 * While they are read, `pending`: the preview waits to mark, so its marks
 * don't change under the eyes; a read that fails leaves them in the latest
 * maker's, with nothing marked moved.
 */
export function usePageHistoryMakers(
  service: PageHistoryService, group: PageHistoryGroup | undefined,
  preview: PageHistorySnapshotResponse | null, compared: PageHistoryComparedVersion | null,
) {
  const many = Boolean(group && new Set(group.authors.map(pageHistoryAuthorKey)).size > 1);
  const versionId = group?.version.id ?? "";
  const sinceId = group?.versionIds.at(-1) ?? versionId;
  const key = `${versionId}\u0000${sinceId}`;
  const displaced = useMemo(() => (preview && compared && preview.versionId === versionId
    ? pageHistoryDisplacedBlocks(compared.blocks, preview.blocks) : null), [compared, preview, versionId]);
  const wanted = many || Boolean(displaced?.size);
  const [read, setRead] = useState<{ key: string; changes: readonly PageHistoryChange[] } | null>(null);
  useEffect(() => {
    if (!wanted) return;
    let live = true;
    service.readPageHistoryChangeWords(versionId, sinceId).then((changes) => {
      if (live && changes) setRead({ key, changes });
    }).catch(() => {
      if (live) setRead({ key, changes: [] });
    });
    return () => { live = false; };
  }, [key, wanted, service, sinceId, versionId]);
  const held = wanted && read?.key === key ? read.changes : null;
  const makers = useMemo(() => (many && held?.length ? pageHistoryMarkMakers(held) : null), [held, many]);
  const moved = useMemo(() => (displaced?.size && held ? pageHistoryMovedBlocks(displaced, held) : undefined), [displaced, held]);
  return { makers, moved, pending: wanted && !held };
}

export function pageHistoryMarks(
  group: PageHistoryGroup, makers: PageHistoryMarkMakers | null, actorLabel: (actorId: string) => string,
  profiles: Readonly<Record<string, PageHistoryActorProfile | undefined>>, time: string,
): PageHistoryMarks {
  const latest = group.authors[0];
  const keyOf = (marked?: PageHistoryMarked) => (marked && makers?.latest.get(pageHistoryMarkKey(marked)))
    || (latest ? pageHistoryAuthorKey(latest) : undefined);
  return {
    color: (marked) => {
      const key = keyOf(marked);
      return key ? pagePresenceColor(key) : undefined;
    },
    author: (marked) => {
      const key = keyOf(marked);
      const author = group.authors.find((candidate) => pageHistoryAuthorKey(candidate) === key) ?? latest;
      return author ? { ...pageHistoryAuthorShown(author, actorLabel, profiles), time } : undefined;
    },
  };
}
