import type { GraphBlock, GraphOperation } from "@/contentGraph";
import { i18next } from "@/i18n";
import { moveRefusalWords } from "@/lib/moveRefusalWords";
import type { NativeEditorGraphAdapter } from "./editorRuntimeTypes";

/** Lines made pages here turned back as they were `drawn`, their `links` gone, as the page's change (turnedLinesBackChange). */
export function turnLinesBackHere(adapter: NativeEditorGraphAdapter, drawn: readonly GraphBlock[], links: readonly string[] = []) {
  adapter.changeLayout((graph) => {
    const { back, operations } = turnedLinesBackChange(graph.blocks, drawn, links);
    if (operations.length === 0) return null;
    const byId = new Map(back.map((block) => [block.id, block])), gone = new Set(links);
    return { graph: { ...graph, blocks: graph.blocks.filter((block) => !gone.has(block.id)).map((block) => byId.get(block.id) ?? block) }, operations };
  });
}

/**
 * The change that turns lines made pages, among `blocks` as they stand, back
 * as they were `drawn`, and takes their `links` away: each such page its
 * line again where it stands, the server putting the page's blocks inside it
 * again and the page in the trash when the change asks (restorePageConversion).
 */
export function turnedLinesBackChange(blocks: readonly GraphBlock[], drawn: readonly GraphBlock[], links: readonly string[] = []) {
  const was = new Map(drawn.map((block) => [block.id, block]));
  const gone = new Set(links);
  const back = blocks.flatMap((block) => {
    const before = was.get(block.id);
    return before && block.type === "child_page" && before.type !== "child_page"
      ? [{ ...block, type: before.type, content: before.content }] : [];
  });
  const operations: GraphOperation[] = [
    ...back.map((block): GraphOperation => ({ kind: "upsertBlock", block: { ...block, afterId: null, restorePageConversion: true } })),
    ...blocks.filter((block) => gone.has(block.id)).map((block): GraphOperation => ({ kind: "deleteBlock", deletion: { blockId: block.id } })),
  ];
  return { back, operations };
}

/** What a refused move of blocks to another page or a database says (moveRefusalWords), "couldn't move" when the server named no reason. */
export function blockMoveRefusal(error: unknown, failed: string = i18next.t("blockMoveToDialog:toast.moveFailed")) {
  return moveRefusalWords(error, failed);
}
