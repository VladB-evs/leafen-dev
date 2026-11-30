import type { GraphBlock, GraphOperation } from "@/contentGraph";
import { i18next } from "@/i18n";
import { moveRefusalWords } from "@/lib/moveRefusalWords";
import type { NativeEditorGraphAdapter } from "./editorRuntimeTypes";
import { refuseJoinedNativeEditorCommand } from "./nativeEditorCommandSteps";

/**
 * Lines turned into pages to go elsewhere — into another page ("페이지
 * 위치:"), into a database ("옮기기") — that the server refused to take,
 * back as they were drawn before the press (`drawn`): no page of theirs left
 * here and no link to one, as nothing went, the way a refused change of
 * Notion's goes back whole. The press's step, joined to the server's half
 * (`step`), is taken back as its ⌘Z takes it and is no step of the page's
 * history any more. When the person did something after it, the lines turn
 * back by a change of their own, which leaves every other block as it
 * stands. Before, the lines stayed pages here and only their links went.
 */
export function putTurnedLinesBack(
  adapter: NativeEditorGraphAdapter, scope: string, step: (forward: boolean) => Promise<boolean>,
  drawn: readonly GraphBlock[], links: readonly string[] = [],
) {
  if (refuseJoinedNativeEditorCommand(scope, step)) return;
  const was = new Map(drawn.map((block) => [block.id, block]));
  const gone = new Set(links);
  adapter.changeLayout((graph) => {
    const back = graph.blocks.flatMap((block) => {
      const before = was.get(block.id);
      return before && block.type === "child_page" && before.type !== "child_page"
        ? [{ ...block, type: before.type, content: before.content }] : [];
    });
    const linked = graph.blocks.filter((block) => gone.has(block.id));
    if (back.length === 0 && linked.length === 0) return null;
    const byId = new Map(back.map((block) => [block.id, block]));
    return {
      graph: { ...graph, blocks: graph.blocks.filter((block) => !gone.has(block.id)).map((block) => byId.get(block.id) ?? block) },
      operations: [
        // The server turns such a page back into its line, the page's blocks
        // inside it again and the page to the trash, when the change asks.
        ...back.map((block): GraphOperation => ({ kind: "upsertBlock", block: { ...block, restorePageConversion: true } })),
        ...linked.map((block): GraphOperation => ({ kind: "deleteBlock", deletion: { blockId: block.id } })),
      ],
    };
  });
}

/** What a refused move of blocks to another page or a database says (moveRefusalWords), "couldn't move" when the server named no reason. */
export function blockMoveRefusal(error: unknown, failed: string = i18next.t("blockMoveToDialog:toast.moveFailed")) {
  return moveRefusalWords(error, failed);
}
