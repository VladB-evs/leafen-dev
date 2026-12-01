import { graphWireBounds, type GraphOperation } from "@/contentGraph";
import { databaseRowPageBounds } from "@/databaseRowPageWire.generated";
import { newId } from "@/lib/ids";
import type { NativePageMetadataChange } from "./nativePageMetadata";
import type { NativeGraphMutation, NativeMetadataMutation, NativeRowValues } from "./nativePageLaneEntries";

// As a page goes, a page's changes made here and not yet answered — one on
// its way, the next waiting in the lane for that one's answer, or one made
// as the page goes — have no time to go one after another: the one waiting
// stayed on the device until Leafen was opened again there, and the server
// held the change before it meanwhile (2026-11-27: a letter typed in a
// table's title cell, a text cell or a row page's title and taken back with
// ⌘Z, the tab closed at once on a server answering in 400 ms; the letter
// stood until the page was opened again in that browser, and for good after
// a private window closed). Sent apart as the page goes, two requests reach
// the server in either order. So they go in one request; each stays kept as
// it was and goes again in its turn after the next opening, where the server
// answers the one it took already as taken: the page ends as it was left.

type Together = { change: NativeGraphMutation; members: string[] };

// What a change holds besides these makes it go by itself.
const IN_TURN = new Set(["mutationId", "operations", "pageId", "words", "typing"]);
const ROW_VALUES = new Set(["mutationId", "operations", "pageId", "rowValues"]);
// Operations the server takes in a change of their own (nativeContentGraphWriteCoordinator.ts).
const ALONE = new Set<string>(["deleteDataSource", "deleteProperty", "deleteRow", "restoreDateCommand"]);

const only = (change: NativeGraphMutation, fields: Set<string>) => Object.entries(change).every(([key, value]) => fields.has(key) || value === undefined);

const deletesBlock = (change: NativeGraphMutation) => (change.operations as GraphOperation[]).some((operation) => operation.kind === "deleteBlock");

// Content changes go as one request of the content route that names each,
// in the order made, under its own ID, with the text written with it
// (`inTurn`): the server takes them one after another, each once, the one
// on its way too — taken first by itself or here, it is answered as taken
// the second time — so a block's deletion goes in its turn with the rest
// (2026-11-30: kept back, a new line's link picker closed by Escape as the
// tab closed left the line on the server until the page was opened again in
// that browser; sent before in a change made of them all under a new ID, the
// deletion was taken, and refused after the reload, the block gone, when it
// went again in its turn). Behind an oldest change that can't go so
// (`behind`), on its way by itself, they go beside it, which may land after
// them: the blocks a deletion takes with it are those the server holds as it
// lands, and a block it deletes that the change makes or moves would come
// back; it waits, kept, for its turn after the next opening. One alone goes
// as itself, under its own ID, which the server takes once however often it
// is sent.
function contentInTurn(chain: readonly NativeGraphMutation[], least: number, behind: boolean): Together | null {
  const going: NativeGraphMutation[] = [];
  for (const change of chain) {
    const operations = change.operations as GraphOperation[];
    if (!only(change, IN_TURN) || !Array.isArray(operations) || operations.length === 0 || operations.some(({ kind }) => ALONE.has(kind))
      || (behind && deletesBlock(change)) || going.length === graphWireBounds.mutationsInTurn) break;
    going.push(change);
  }
  if (going.length < least) return null;
  const members = going.map(({ mutationId }) => mutationId);
  const turns = going.map(({ mutationId, operations, words, typing }) => ({ mutationId, operations: operations as GraphOperation[],
    ...(words ? { words } : {}), ...(typing ? { typing } : {}) }));
  if (turns.length === 1) return { change: { ...turns[0], pageId: chain[0].pageId }, members };
  return { change: { mutationId: newId(), operations: [], pageId: chain[0].pageId, inTurn: turns }, members };
}

// A row's values written by its page's route (rowValuesKept.ts), each over
// the values the server held as it was made (`expected`), go so too: one
// request of the row's writes in the order made, each under its own ID
// (`inTurn`), which the route takes one after another, each once, over what
// it expected — one taken already, by itself or here, is answered as taken
// (2026-11-30: sent as one write made of them all under a new ID, each went
// again in its turn after the next opening and was refused for the value it
// was written over, which a later one had changed). One alone goes as itself.
function rowValuesInTurn(chain: readonly NativeGraphMutation[], least: number): Together | null {
  const rowId = chain[0]?.rowValues?.rowId;
  const going: { mutationId: string; input: NonNullable<NativeRowValues["input"]> }[] = [];
  for (const change of chain) {
    const row = change.rowValues, input = row?.input;
    if (!only(change, ROW_VALUES) || change.operations.length > 0 || !row || !input || row.rowId !== rowId || row.taskStatus
      || row.presentation || input.restoreDateCommand || input.redo || input.inTurn || going.length === databaseRowPageBounds.valuesInTurn) break;
    going.push({ mutationId: change.mutationId, input });
  }
  if (!rowId || going.length < least) return null;
  const members = going.map(({ mutationId }) => mutationId);
  if (going.length === 1) {
    return { change: { mutationId: going[0].mutationId, operations: [], pageId: chain[0].pageId, rowValues: { rowId, input: going[0].input } }, members };
  }
  const inTurn = going.map(({ mutationId, input: { values, expected, options } }) => ({ mutationId, values, ...(expected ? { expected } : {}),
    ...(options ? { options } : {}) }));
  return { change: { mutationId: newId(), operations: [], pageId: chain[0].pageId, rowValues: { rowId, input: { values: {}, inTurn } } }, members };
}

/**
 * What of a page's changes not yet answered here, oldest first, goes in one
 * request as the page goes, and which of them it holds; null when none can.
 * The oldest may be on its way: it goes with those behind it when it can, or
 * else by itself (nativePageMutationLeaving.ts) and they beside it.
 * One alone goes as itself would, a content change under its own ID: it may
 * not have gone yet, its turn in the lane still to come (2026-11-27: a ⌘Z's
 * change waited between two steps of the lane as the page went, on a
 * NAS-like server), and sent twice it is taken once.
 */
export function changesGoingTogether(chain: readonly NativeGraphMutation[]): Together | null {
  if (chain.length === 0) return null;
  if (chain.length === 1) return contentInTurn(chain, 1, false) ?? rowValuesInTurn(chain, 1);
  const fromOldest = contentInTurn(chain, 2, false) ?? rowValuesInTurn(chain, 2);
  if (fromOldest) return fromOldest;
  const behind = chain.slice(1);
  return contentInTurn(behind, 1, true) ?? rowValuesInTurn(behind, 1);
}

/**
 * A page's settings changes not yet answered here, oldest first, as one
 * change as the page goes: on the page the oldest was made on, each one's
 * fields over the ones before it — a title with the marks it was written
 * with — naming them all (`after`), and with a new ID. Sent apart, the one
 * behind was refused for its base cursor once the one ahead of it landed
 * (2026-11-27: a page title's letter on its way and its ⌘Z made as the tab
 * closed; the letter stood until Leafen was opened again). It carries them
 * (`carriesAfter`): the server takes it past that cursor when the page's last
 * change is one of them, and them with it (page_metadata_after_own.go); each
 * stays kept as it was, answered as taken after the next opening. Null for one alone, which goes as itself,
 * and for a wiki's page, whose changes the wiki's route holds to the title
 * each was typed on (sendKeptPageMetadata).
 */
export function settingsGoingTogether(chain: readonly NativeMetadataMutation[]): NativeMetadataMutation | null {
  if (chain.length < 2 || chain.some(({ baseline }) => baseline.wikiDataSourceId)) return null;
  let change: NativePageMetadataChange = {};
  for (const member of chain) {
    // A title written again takes its own marks (none for plain words).
    const { titleSpans: _spans, ...words } = change;
    change = { ...(member.change.title === undefined ? change : words), ...member.change };
  }
  // A place taken only to keep an order shown stays so only when each one was.
  const { keepLastEdit: _kept, ...joined } = change;
  return { baseline: chain[0].baseline, change: chain.every((member) => member.change.keepLastEdit) ? change : joined, mutationId: newId(),
    pageId: chain[0].pageId, after: chain.map(({ mutationId }) => mutationId), carriesAfter: true };
}
