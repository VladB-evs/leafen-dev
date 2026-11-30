import type { ContentGraph, GraphBlock } from "@/contentGraph";
import { confirmBlockRemoval } from "@/components/editor/databaseBlockRemoval";
import { requestEditorBlockCommand } from "@/components/editor/editorCommands";
import { removeEditorBlocks } from "@/components/editor/editorGraphModel";
import { choosePageBlocks } from "@/components/editor/pageUndo";
import { createBlockMoveService } from "@/lib/blockMoveService";
import { sendContentGraphChange } from "@/lib/contentGraphSend";
import type { Session } from "@/types";

/**
 * A sidebar database row's menu, open, chooses its database's block in the
 * page open beside, which stays chosen once the menu closes, by Escape or a
 * choice, as Notion's (seen 2026-11-30 in Chrome at 1440 in two tabs, an
 * inline database under its page and among favorites: the block washed
 * blue with the menu open and after it). Where its page isn't open, nothing.
 */
export function chooseDatabaseBlock(pageId: string, blockId: string) {
  choosePageBlocks(pageId, [blockId]);
}

/**
 * A sidebar database's "복제 ›": a copy right under it on its page, with
 * its rows or without them, as Notion's (seen 2026-11-30: "w3094 qzx db
 * (1)" under the original, in the tree too). Where its page is open, its
 * own block menu's command makes it, a step of that page's history.
 */
export async function duplicateSidebarDatabase(session: Session, pageId: string, block: Pick<GraphBlock, "id" | "parentId">, withoutContent: boolean) {
  if (requestEditorBlockCommand(block.id, withoutContent ? "duplicateWithoutContent" : "duplicate")) return;
  await createBlockMoveService(session).copy({
    blockId: block.id, destinationPageId: pageId, sourcePageId: pageId, withoutContent,
    placeAfter: block.id, ...(block.parentId ? { placeParent: block.parentId } : {}),
  });
}

/**
 * A sidebar database's "휴지통으로 이동": asked first, as its block's own
 * removal asks ("데이터베이스를 휴지통으로 이동하시겠어요?", Notion's, seen
 * 2026-11-30 from the sidebar too), then its block leaves its page, kept for
 * a server out of reach, and its pages go to the trash with it. False when
 * the question was cancelled.
 */
export async function trashSidebarDatabase(session: Session, pageId: string, graph: ContentGraph, blockId: string) {
  if (!await confirmBlockRemoval(graph, [blockId])) return false;
  await sendContentGraphChange(session, pageId, removeEditorBlocks(graph, [blockId]).operations);
  return true;
}
