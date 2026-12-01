import { compareGraphOrder, emptyContentGraph, type ContentGraph, type GraphBlock, type GraphOperation } from "@/contentGraph";
import { graphWireErrorCodes } from "@/contentGraphWire.generated";
import { collectContentGraphStructure } from "@/lib/authenticatedContentGraph";
import { blockChangeTextOf, type BlockChangeText } from "@/lib/blockChangeText";
import { sendContentGraphChange, sendContentGraphChangeNow } from "@/lib/contentGraphSend";
import { errorField } from "@/lib/errorField";
import { newId } from "@/lib/ids";
import type { Session } from "@/types";

// A page's block change the server refused for naming what the page doesn't
// hold — a block another page holds, or one a change refused before it was to
// make — is made again once, as the page shows it, placed among what the
// server holds: refused alone, what it made was never made, and every change
// after it that names those blocks was refused in turn, the page read again
// without them and what was typed in them gone (2026-11-30, NAS condition,
// CPU ×4: a new page's first line made after another page's line, 3 of 6).

type Placed = { parentId: string | null; afterId: string | null };

/**
 * The change made again: each block it makes, or moves where the server
 * holds none, made where the page drew it, after the nearest block before it
 * there that the server holds or this change makes first, under a parent
 * held so (else at the top level); its changes of blocks the server holds
 * placed so too; a deletion of one it doesn't hold left out. Null for a
 * change of more than blocks, or one that leaves nothing to make. One that
 * stays as it was goes again as it is: the server holds by now all it names,
 * made by a change before it that was itself made again meanwhile. A turn of
 * the outbox sends a kept change ahead of its writer, whose earlier change it
 * names may be refused then, and the writer hears that answer as its own
 * (nativeLaneKeeping.ts); taken as final, its line was never made
 * (2026-11-30, NAS condition, a new page's first line refused: 6 of 12 pages
 * lost a line).
 */
export function remadeBlockChange(refused: readonly GraphOperation[], drawn: ContentGraph, held: ReadonlySet<string>): GraphOperation[] | null {
  if (refused.some(({ kind }) => kind !== "upsertBlock" && kind !== "moveBlock" && kind !== "deleteBlock")) return null;
  const there = new Set(held);
  const byId = new Map(drawn.blocks.map((block) => [block.id, block]));
  const siblings = new Map<string | null, GraphBlock[]>();
  for (const block of drawn.blocks) siblings.set(block.parentId, [...siblings.get(block.parentId) ?? [], block]);
  for (const list of siblings.values()) list.sort(compareGraphOrder);
  const placed = (blockId: string, { parentId, afterId }: Placed): Placed => {
    const parent = parentId !== null && there.has(parentId) ? parentId : null;
    if (parent === parentId && (afterId === null || there.has(afterId))) return { parentId, afterId };
    const shownIn = byId.get(blockId)?.parentId ?? null;
    const before = shownIn === parent ? siblings.get(parent) ?? [] : [];
    const at = before.findIndex((block) => block.id === blockId);
    const after = before.slice(0, at < 0 ? 0 : at).reverse().find((block) => there.has(block.id));
    return { parentId: parent, afterId: after?.id ?? null };
  };
  const again: GraphOperation[] = [];
  for (const operation of refused) {
    if (operation.kind === "upsertBlock") {
      again.push({ ...operation, block: { ...operation.block, ...placed(operation.block.id, operation.block) } });
      there.add(operation.block.id);
    } else if (operation.kind === "moveBlock") {
      const { blockId } = operation.move;
      const block = byId.get(blockId);
      if (there.has(blockId)) again.push({ ...operation, move: { ...operation.move, ...placed(blockId, operation.move) } });
      else if (block) {
        again.push({ kind: "upsertBlock", block: { ...block, ...placed(blockId, operation.move) } });
        there.add(blockId);
      }
    } else if (operation.kind === "deleteBlock" && there.has(operation.deletion.blockId)) again.push(operation);
  }
  return again.length ? again : null;
}

/**
 * A page's change sent through the outbox (sendContentGraphChange) and, the
 * server refusing its blocks for what the page doesn't hold, made again once
 * as remadeBlockChange has it, with the text written with it, straight to the
 * server: behind it the outbox keeps the changes made after it, which then
 * find what they name. `drawn` gives the page as drawn when it was sent, or
 * null; the refusal stands where nothing is made again.
 */
export function sendRemadeWhenRefused(session: Session, drawn: (pageId: string) => ContentGraph | null) {
  return async (pageId: string, mutationId: string, operations: GraphOperation[], signal: AbortSignal, text?: BlockChangeText) => {
    const shown = drawn(pageId) ?? emptyContentGraph;
    try {
      return await sendContentGraphChange(session, pageId, operations, { mutationId, signal, ...text });
    } catch (error) {
      if (signal.aborted || errorField(error, "code") !== graphWireErrorCodes.referenceInvalid) throw error;
      const held = await collectContentGraphStructure(session, pageId, () => !signal.aborted).catch(() => null);
      const again = held ? remadeBlockChange(operations, shown, new Set(held.graph.blocks.map(({ id }) => id))) : null;
      if (!again || signal.aborted) throw error;
      return await sendContentGraphChangeNow(session, pageId, { mutationId: newId(), operations: again, ...blockChangeTextOf(text ?? {}) }, signal)
        .catch(() => { throw error; });
    }
  };
}
