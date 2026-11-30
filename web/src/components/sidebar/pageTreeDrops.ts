import type { TFunction } from "i18next";
import { droppedBlockMove } from "@/components/editor/blockMoveHistory";
import { moveRefusalWords } from "@/lib/moveRefusalWords";
import { pageDuplicationDestinationLocked } from "@/lib/pageDuplicationService";
import { lockedForMeHere } from "@/lib/pageUnlockSession";
import type { PageNameReader } from "@/lib/pageNames";
import type { useProductToast } from "@/lib/productToast";
import type { Page } from "@/types";
import { confirmMovePrivate } from "../movePrivateConfirm";
import type { PageTreeRowContextValue } from "./pageTreeContext";
import { pageDropPlan, type PageTreeDropIntent } from "./pageTreeModel";
import type { SectionOrder } from "./sidebarSectionOrder";

/** What a sidebar row's drops read and do, as the row has them. */
export type PageTreeRowDrops = {
  context: Pick<PageTreeRowContextValue, "store" | "pageAccess" | "canCreateRoot" | "privateRootClosed" | "onDuplicatePage" | "onPageMetadataChange"
    | "onPageChange" | "onTransferBlock">;
  page: Page;
  depth: number;
  sharedRoot: boolean;
  sectionOrder: SectionOrder | null;
  pageNames: PageNameReader;
  notify: ReturnType<typeof useProductToast>["notify"];
  t: TFunction;
  /** Calls off the row's operation under way and starts the next. */
  startOperation(): AbortController;
  setExpanded(expanded: boolean): void;
};

const aborted = (error: unknown) => error instanceof DOMException && error.name === "AbortError";

/**
 * A page or blocks dropped on a sidebar row: a page goes before, after or
 * inside it (a copy with ⌥), blocks into it. One the server refuses says
 * why, as every screen sending something somewhere says it (moveRefusalWords):
 * a page one may only view or comment on, a lock, another workspace — or
 * that it failed, when the server named no reason.
 */
export function pageTreeRowDrops(row: PageTreeRowDrops) {
  const { context, page, notify, t } = row;
  const { store, pageAccess } = context;
  const pageId = page.id;
  const plan = (draggedId: string, intent: PageTreeDropIntent, copy: boolean, pages = store.get().pages) => pageDropPlan({
    copy, draggedPageId: draggedId, intent, pages, targetPageId: pageId, targetSharedRoot: row.sharedRoot,
    canEditPage: pageAccess.canEdit, canCreateRoot: context.canCreateRoot, privateRootClosed: context.privateRootClosed,
  });

  // A drag reads the page list as it is then.
  function canDropPage(draggedId: string, intent: PageTreeDropIntent, copy: boolean) {
    return plan(draggedId, intent, copy);
  }

  function canDropBlocks(sourcePageId: string, copy: boolean) {
    // A page unlocked for the reader in this tab takes them, as the server reads its lock (pageLockedFor).
    return !lockedForMeHere(page) && pageAccess.canEdit(pageId) && sourcePageId !== pageId
      && (copy || pageAccess.canEdit(sourcePageId));
  }

  async function dropPage(draggedId: string, intent: PageTreeDropIntent, copy: boolean) {
    const { pages, pagesById } = store.get();
    const planned = plan(draggedId, intent, copy, pages);
    const dragged = pagesById[draggedId];
    if (!planned || !dragged) {
      notify(t(copy ? "pageTreeItem:cantCopyPageHere" : "pageTreeItem:cantMovePageHere"));
      return;
    }
    // A page moved to the top of private pages is shared with no one.
    if (!copy && planned.teamspaceId === "" && dragged.teamspaceId && !await confirmMovePrivate(row.pageNames.title(dragged))) {
      return;
    }
    // Put by hand among the top rows of the private or shared pages, sorted by
    // last edit, it first asks to sort them by hand, as Notion's (seen
    // 2026-11-14), and goes where it was put among them as they showed.
    const kept = row.sectionOrder && row.depth === 0 && intent !== "inside" ? await row.sectionOrder.toManual() : undefined;
    if (kept === null) return;
    const placed = kept?.size
      ? plan(draggedId, intent, copy, pages.map((each) => kept.has(each.id) ? { ...each, position: kept.get(each.id)! } : each)) ?? planned
      : planned;
    const controller = row.startOperation();
    try {
      // A copy is made where it goes, so a page under a locked page copies out.
      const subject = copy
        ? await context.onDuplicatePage(dragged, controller.signal, { parentId: placed.parentId })
        : dragged;
      // A move the server refuses is put back and said by the page's own change (changePageMetadata), with its reason.
      const result = await context.onPageMetadataChange(subject, placed, controller.signal);
      if (controller.signal.aborted || result === false) return;
      context.onPageChange(typeof result === "object" ? result : { ...subject, ...placed });
      if (intent === "inside") row.setExpanded(true);
    } catch (error) {
      if (aborted(error)) return;
      notify(copy && pageDuplicationDestinationLocked(error)
        ? t("pageTreeItem:cantCopyIntoLockedPage")
        : moveRefusalWords(error, t(copy ? "pageTreeItem:couldntCopyPage" : "pageTreeItem:couldntMovePage")), "error");
    }
  }

  async function dropBlocks(blockIds: string[], sourcePageId: string, copy: boolean) {
    if (blockIds.length === 0 || !canDropBlocks(sourcePageId, copy)) {
      notify(t(copy ? "pageTreeItem:cantCopyBlocksHere" : "pageTreeItem:cantMoveBlocksHere"));
      return;
    }
    // Moved from the page an editor shows, they leave it at the drop and the
    // move is one step of its ⌘Z, with no notice, as Notion's (seen
    // 2026-11-13); refused, they are back and it says why (moveBlocksToPage).
    const move = !copy && page.kind !== "database" ? droppedBlockMove(sourcePageId) : undefined;
    if (move) {
      void move(blockIds, pageId).catch((error: unknown) => notify(moveRefusalWords(error, t("pageTreeItem:couldntMoveBlocks")), "error"));
      return;
    }
    const controller = row.startOperation();
    try {
      for (const blockId of blockIds) {
        await context.onTransferBlock({ blockId, copy, destinationPageId: pageId, signal: controller.signal, sourcePageId });
      }
      notify(t(copy ? "pageTreeItem:copiedBlocks" : "pageTreeItem:movedBlocks", { count: blockIds.length }), "success");
    } catch (error) {
      if (aborted(error)) return;
      notify(moveRefusalWords(error, t(copy ? "pageTreeItem:couldntCopyBlocks" : "pageTreeItem:couldntMoveBlocks")), "error");
    }
  }

  return { canDropPage, canDropBlocks, dropPage, dropBlocks };
}
