import { blockInPlace, type ContentGraph, type GraphOperation } from "@/contentGraph";
import { duplicateEditorBlocks } from "@/components/editor/editorBlockCopies";
import { sendContentGraphChange } from "@/lib/contentGraphSend";
import type { Session } from "@/types";

/**
 * Duplicates a block of a page that isn't open, as the editor's "복제" does:
 * the copy after it, the blocks moved to make room for it written too.
 */
export function duplicateHeldBlock(session: Session, pageId: string, graph: ContentGraph, blockId: string) {
  const copied = duplicateEditorBlocks(graph, [blockId]);
  const before = new Map(graph.blocks.map((block) => [block.id, block.position]));
  const moved = copied.graph.blocks.flatMap((block) => before.has(block.id) && before.get(block.id) !== block.position
    ? [{ kind: "upsertBlock", block: blockInPlace(block) } satisfies GraphOperation] : []);
  return sendContentGraphChange(session, pageId, [...moved, ...copied.operations]);
}
