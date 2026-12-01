import { useEffect, useState } from "react";
import { api } from "@/api";
import { usePageLockState } from "@/components/product/usePageLockState";
import { useProductPagesSelect } from "@/components/product/productPagesStore";
import { drawGraphBeside, onGraphChanged } from "@/lib/sidebarGraphFollow";
import type { Session } from "@/types";

/**
 * Whether its page's lock keeps the person from changing a file opened where
 * the page isn't open — the library's window on one of its documents — read
 * as the open page reads it (usePageLockState), so a lock changed after the
 * window opened, by another person, in another tab or by an agent, shows in
 * the window within a second or two, not at a refused save: a page as the
 * page list holds it, whose lock the workspace's change socket brings within
 * about a second (useWorkspaceChangeFollow.ts); a database item's page, which
 * the list doesn't hold, read again each time the page holding its database
 * changes — its lock changing is such a change — which that socket says as
 * it says the sidebar's drawings' (lib/sidebarGraphFollow.ts). Undefined
 * until an item's lock is first read; nothing is read for a person who can't
 * edit the page, whom its lock doesn't concern.
 */
export function useAwayPageLockedForMe(session: Session, pageId: string, containerPageId: string | undefined, canEdit: boolean) {
  const listed = useProductPagesSelect((product) => (canEdit ? product?.pages.find((page) => page.id === pageId) ?? null : null));
  const isListed = Boolean(listed);
  const [item, setItem] = useState<{ id: string; isLocked: boolean } | null>(null);
  useEffect(() => {
    if (!canEdit || isListed || !containerPageId) return undefined;
    let live = true;
    const read = () => void api.pageLock(session, pageId).then((state) => {
      if (live) setItem((now) => (now?.id === pageId && now.isLocked === state.locked ? now : { id: pageId, isLocked: state.locked }));
    }, () => undefined);
    read();
    const stopDrawing = drawGraphBeside(containerPageId);
    const stopHearing = onGraphChanged(containerPageId, read);
    return () => {
      live = false;
      stopDrawing();
      stopHearing();
    };
  }, [canEdit, containerPageId, isListed, pageId, session]);
  const page = listed ?? (item?.id === pageId ? item : null);
  const { lockedForMe } = usePageLockState(session, page);
  return page ? lockedForMe : undefined;
}
