import type { ContentGraph, GraphBlockType, GraphOperation } from "@/contentGraph";
import { keepBlockTexts } from "@/lib/blockTextKept";
import { editorDescendantIds } from "./editorBlockIndex";
import { pageTitleContent } from "./pageBlock";

/**
 * A change of block types as the page sends it. Blocks becoming pages carry
 * the title of the text this writer chose, even when its collaboration update
 * reaches the server after the structure change.
 */
export function turnedPageTitles(
  graph: ContentGraph, operations: GraphOperation[], type: GraphBlockType, text: (block: ContentGraph["blocks"][number]) => string, omit?: string,
): GraphOperation[] {
  if (type !== "child_page") return operations;
  return operations.map((operation) => {
    if (operation.kind !== "upsertBlock") return operation;
    const source = graph.blocks.find((block) => block.id === operation.block.id);
    return source?.type !== "child_page" ? {
      ...operation, block: { ...operation.block, content: {
        ...operation.block.content, ...pageTitleContent(source ? text(source) : "", omit),
      } },
    } : operation;
  });
}

/**
 * What stands inside blocks a change makes pages of goes into those pages
 * with the server's move, out of this page's text, and comes back as the
 * change is taken back: kept for the undo of what was typed in it
 * (blockTextKept.ts).
 */
export function keepTextTurnedIntoPages(document: Parameters<typeof keepBlockTexts>[0], graph: ContentGraph, operations: readonly GraphOperation[]) {
  const turned = operations.flatMap((operation) => operation.kind === "upsertBlock" && operation.block.type === "child_page"
    && graph.blocks.some((block) => block.id === operation.block.id && block.type !== "child_page") ? [operation.block.id] : []);
  if (turned.length) keepBlockTexts(document, [...editorDescendantIds(graph, turned)].filter((id) => !turned.includes(id)));
}
