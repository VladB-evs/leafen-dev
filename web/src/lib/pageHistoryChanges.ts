import type {
  PageHistoryBlock, PageHistoryDatabase, PageHistoryDatabaseRow, PageHistorySnapshotResponse,
} from "@/pageHistoryWire.generated";
import {
  pageHistorySpanChanges, pageHistoryTextChanges, type PageHistoryTextMakers, type PageHistoryTextPart,
} from "@/lib/pageHistoryTextDiff";
import { pageHistoryMarkKey, type PageHistoryMarkMakers } from "@/lib/pageHistoryMakers";
import type { TextSpan } from "@/lib/types";

export { pageHistoryTextChanges, type PageHistoryTextPart };

// What a version changed, as Notion's version history marks it (seen
// 2026-10-01): the block it changed outlined in blue, the words it added on
// its author's color's tint, and the words it took out struck through in
// that color where they stood. A database's rows are marked the same way: a
// new row on the tint, a changed row outlined with its changed values on the
// tint, and a row taken away kept where it stood, outlined, on red. Where
// more than one maker changed the entry, each one's words in their own color
// (pageHistoryMakers.ts).

// A page's maker and last editor, each with when, which a version reads from
// the versions (page_history_automatic_values.go), not a value it changed:
// Notion's version preview outlines the value an edit changed, never its
// last edited time or editor (seen 2026-11-18 at 1416).
const AUTOMATIC_VALUE_TYPES = new Set(["created_time", "created_by", "last_edited_time", "last_edited_by"]);

/** Whether a property's value in a version is an automatic one. */
function automaticValue(before?: { type?: string }, after?: { type?: string }) {
  return AUTOMATIC_VALUE_TYPES.has(after?.type ?? before?.type ?? "");
}

/** Two stored values the same apart from their keys' order, which a version's
 *  copy and a restored one keep differently: a restore isn't a change. */
function sameStoredValue(left: unknown, right: unknown): boolean {
  if (left === right) return true;
  if (typeof left !== "object" || typeof right !== "object" || left === null || right === null) return false;
  if (Array.isArray(left) || Array.isArray(right)) {
    return Array.isArray(left) && Array.isArray(right) && left.length === right.length
      && left.every((item, index) => sameStoredValue(item, right[index]));
  }
  const leftKeys = Object.keys(left), rightKeys = Object.keys(right);
  return leftKeys.length === rightKeys.length && leftKeys.every((key) => Object.hasOwn(right, key)
    && sameStoredValue((left as Record<string, unknown>)[key], (right as Record<string, unknown>)[key]));
}

/**
 * The blocks a version changed from the one before it, each with its text's
 * parts: a new block's text added whole, a changed one's words compared
 * character by character (pageHistorySpanChanges), its mentions and
 * formatting as each side held them where `spansOf` reads them, and a name
 * that isn't its words (a file's, a page's) word by word. A restore brings
 * its new blocks back whole, their words as they read, each among `returned`
 * (the preview tints the block, PageHistoryPreview).
 */
export function pageHistoryBlockChanges(
  before: readonly PageHistoryBlock[],
  after: readonly PageHistoryBlock[],
  textOf: (block: PageHistoryBlock) => string,
  /** Whether `before` holds all its version's blocks; a partial one marks no block as new. */
  beforeComplete = true,
  returned?: Set<string>,
  /** A block's text as its spans, when they read as textOf's text; else its text plain. */
  spansOf?: (block: PageHistoryBlock) => readonly TextSpan[] | null,
  /** Who made a block's words, where more than one maker changed the entry. */
  makers?: PageHistoryMarkMakers | null,
) {
  // A block's text as its spans, whether it has spans of its own, and
  // whether they are its words rather than a name.
  const read = (block: PageHistoryBlock, text: string) => {
    const spans = spansOf?.(block);
    return { spans: spans ?? (text ? [{ text }] : []), rich: Boolean(spans), words: Boolean(spans) || text === block.plainText.trim() };
  };
  const previous = new Map(before.map((block) => [block.id, block]));
  const changes = new Map<string, PageHistoryTextPart[]>();
  const madeBy = (block: PageHistoryBlock): PageHistoryTextMakers | undefined => {
    const key = pageHistoryMarkKey({ block: block.id });
    const latest = makers?.latest.get(key);
    if (!latest) return undefined;
    const steps = (makers!.states.get(key) ?? []).map((state) => {
      const held = { ...block, content: state.content, plainText: state.plainText };
      return { by: state.by, spans: read(held, textOf(held)).spans };
    });
    return { steps, latest };
  };
  for (const block of after) {
    const old = previous.get(block.id);
    const text = textOf(block);
    if (!old) {
      if (!beforeComplete) continue;
      returned?.add(block.id);
      const maker = returned ? undefined : madeBy(block);
      changes.set(block.id, !text ? [] : returned ? [{ text }]
        : maker ? pageHistorySpanChanges([], read(block, text).spans, false, maker) : [{ text, change: "added" }]);
      continue;
    }
    if (
      old.type === block.type && old.parentId === block.parentId && old.plainText === block.plainText
      && sameStoredValue(old.content, block.content)
    ) continue;
    const was = read(old, textOf(old)), now = read(block, text);
    const parts = pageHistorySpanChanges(was.spans, now.spans, !was.words && !now.words, madeBy(block));
    // Plain on both sides, the parts are their text alone.
    changes.set(block.id, was.rich || now.rich ? parts
      : parts.map(({ text, change, by }) => (change ? { text, change, ...(by ? { by } : {}) } : { text })));
  }
  return changes;
}

export type PageHistoryRowMark = {
  row: PageHistoryDatabaseRow;
  change?: "added" | "changed" | "removed";
  /** A changed row's properties whose values changed. */
  changed?: ReadonlySet<string>;
};

/**
 * A version's database rows against the entry before it, in the order the
 * version shows them with each row taken away after the row it followed.
 * Without the database before, every row is new; rows past the first rows
 * either side reads are left unmarked.
 */
export function pageHistoryDatabaseRowChanges(
  before: PageHistoryDatabase | undefined,
  after: PageHistoryDatabase,
): PageHistoryRowMark[] {
  const afterRows = after.rows ?? [];
  if (!before) return afterRows.map((row) => ({ row, change: "added" }));
  const beforeRows = before.rows ?? [];
  const previous = new Map(beforeRows.map((row) => [row.id, row]));
  const marks = afterRows.map((row): PageHistoryRowMark => {
    const old = previous.get(row.id);
    if (!old) return before.hasMoreRows ? { row } : { row, change: "added" };
    const changed = new Set<string>();
    for (const propertyId of new Set([...Object.keys(old.values), ...Object.keys(row.values)])) {
      if (!automaticValue(old.values[propertyId], row.values[propertyId])
        && !sameStoredValue(old.values[propertyId] ?? null, row.values[propertyId] ?? null)) changed.add(propertyId);
    }
    return changed.size ? { row, change: "changed", changed } : { row };
  });
  if (after.hasMoreRows) return marks;
  const kept = new Set(afterRows.map((row) => row.id));
  const removedAfter = new Map<string, PageHistoryRowMark[]>();
  let followed = "";
  for (const row of beforeRows) {
    if (kept.has(row.id)) {
      followed = row.id;
      continue;
    }
    removedAfter.set(followed, [...(removedAfter.get(followed) ?? []), { row, change: "removed" }]);
  }
  return [
    ...(removedAfter.get("") ?? []),
    ...marks.flatMap((mark) => [mark, ...(removedAfter.get(mark.row.id) ?? [])]),
  ];
}

/** The key of a database's further source's table: its block and the source. */
export function pageHistoryTableKey(blockId: string, dataSourceId: string) {
  return `${blockId}:${dataSourceId}`;
}

/**
 * Each table a version's databases show, by its key: a database's own (its
 * first source's) by its block, and each further source's of a database of
 * several by its block and that source (pageHistoryTableKey). A linked
 * source's, which the version doesn't keep, marks nothing.
 */
function pageHistoryTables(databases: readonly PageHistoryDatabase[]) {
  return databases.flatMap((database) => [
    [database.blockId, database] as const,
    ...(database.sources ?? []).filter((source) => source.dataSourceId !== database.dataSourceId && !source.linked)
      .map((source) => [pageHistoryTableKey(database.blockId, source.dataSourceId ?? ""), source] as const),
  ]);
}

/**
 * Each table of a version's databases against the entry before it, by its
 * key. A version's databases come whole with its first blocks, so one
 * missing before is new.
 */
export function pageHistoryDatabaseChanges(before: readonly PageHistoryDatabase[], after: readonly PageHistoryDatabase[]) {
  const previous = new Map(pageHistoryTables(before));
  return new Map(pageHistoryTables(after).map(([key, table]) => [
    key, pageHistoryDatabaseRowChanges(previous.get(key), table),
  ]));
}

/**
 * Each database's properties whose names a version changed from the entry
 * before it, by its block, as Notion marks a renamed property's column head
 * (seen 2026-10-01).
 */
export function pageHistoryRenamedProperties(before: readonly PageHistoryDatabase[], after: readonly PageHistoryDatabase[]) {
  const previous = new Map(pageHistoryTables(before));
  const renamed = new Map<string, ReadonlySet<string>>();
  for (const [key, table] of pageHistoryTables(after)) {
    const names = new Map((previous.get(key)?.properties ?? []).map((property) => [property.id, property.name]));
    const changed = new Set((table.properties ?? [])
      .filter((property) => names.has(property.id) && names.get(property.id) !== property.name)
      .map((property) => property.id));
    if (changed.size) renamed.set(key, changed);
  }
  return renamed;
}

/**
 * The databases a version changed themselves, not only their rows, by their
 * blocks: their properties (a name, a kind, an option) or their views, as
 * Notion counts its database block as a change of its own and outlines it
 * (seen 2026-11-13 and again 2026-11-15, a property renamed by hand and
 * through the API); and a row added, which a person adds through a view,
 * changing its rows' order (Notion's "1 / 2개 변경 사항", the database then
 * the row, seen 2026-11-13 and 2026-11-15 by hand; a row only the API added
 * left the view alone, one change, which a version here can't tell apart).
 * A row's value changed alone leaves the database block unmarked, as
 * Notion's (seen 2026-11-15).
 */
export function pageHistoryChangedDatabases(
  before: readonly PageHistoryDatabase[],
  after: readonly PageHistoryDatabase[],
  rowChanges: ReadonlyMap<string, readonly PageHistoryRowMark[]>,
) {
  const previous = new Map(pageHistoryTables(before));
  const changed = new Set<string>();
  for (const [key, table] of pageHistoryTables(after)) {
    const old = previous.get(key);
    if (!old) continue;
    if (!sameStoredValue(old.properties ?? [], table.properties ?? []) || !sameStoredValue(old.views ?? [], table.views ?? [])
      || rowChanges.get(key)?.some((mark) => mark.change === "added")) {
      changed.add(table.blockId);
    }
  }
  return changed;
}

/**
 * A database page's properties whose values a version changed from the entry
 * before it, as Notion's preview outlines a row page's changed value and counts
 * it as a change ("1 / 1개", seen once on 2026-11-15: a status
 * set to "할 일"). Without the values before (the page's first entry, or a page
 * that isn't a database's), none.
 */
export function pageHistoryChangedValues(before: PageHistorySnapshotResponse["values"], after: PageHistorySnapshotResponse["values"]) {
  const changed = new Set<string>();
  if (!before || !after) return changed;
  for (const propertyId of new Set([...Object.keys(before), ...Object.keys(after)])) {
    if (!automaticValue(before[propertyId], after[propertyId])
      && !sameStoredValue(before[propertyId]?.value ?? null, after[propertyId]?.value ?? null)) changed.add(propertyId);
  }
  return changed;
}

/**
 * What a version changed from the entry before it, for its preview: its
 * blocks' words, its databases' rows and renamed properties, a database
 * page's changed values, and, the version whole, the entry before's blocks
 * to keep the deleted ones from.
 */
export function pageHistoryComparison(
  preview: PageHistorySnapshotResponse | null,
  before: PageHistoryComparedVersion | null,
  textOf: (block: PageHistoryBlock) => string,
  /**
   * What made the version (pageHistoryGroupSources). A restore of an older
   * one ("restore"): the blocks it brought back are tinted whole with their
   * words as they read, as Notion's preview marks a block a restore brought
   * back (seen 2026-11-15 and twice 2026-11-16 in Chrome — a block added
   * new, by hand or through the API, keeps its words on the tint). A page
   * locked or unlocked ("page_lock"): its title is the change, outlined, as
   * Notion's preview of a lock's version (seen 2026-11-16, a lock and an
   * unlock: "1 / 1", the title outlined).
   */
  sources: ReadonlySet<string> = new Set(),
  /** A block's text as its spans (pageHistoryBlockChanges). */
  spansOf?: (block: PageHistoryBlock) => readonly TextSpan[] | null,
  /** Who made each change, where more than one maker changed the entry (pageHistoryMarkMakers). */
  makers?: PageHistoryMarkMakers | null,
  /** The blocks the version moved (pageHistoryMovedBlocks). */
  moved?: ReadonlySet<string>,
) {
  if (!preview || !before) return null;
  const restored = sources.has("restore");
  // A database the version deleted isn't among what it marks: Notion's
  // preview leaves an inline or a full-page one out, uncounted, its change
  // list naming only the page edited (seen 2026-11-07).
  const databaseBlocks = new Set(before.databases.map((database) => database.blockId));
  const titleBefore = (before.title ?? "").trim();
  const titleAfter = (preview.title ?? "").trim();
  const rowChanges = pageHistoryDatabaseChanges(before.databases, preview.databases ?? []);
  const returnedBlocks = restored ? new Set<string>() : undefined;
  const titleKey = pageHistoryMarkKey({ title: true });
  const titleMakers = makers?.latest.get(titleKey) ? {
    latest: makers.latest.get(titleKey),
    steps: (makers.states.get(titleKey) ?? []).map((state) => ({ by: state.by, spans: [{ text: state.plainText.trim() }] })),
  } : undefined;
  const changes = pageHistoryBlockChanges(before.blocks, preview.blocks, textOf, before.complete, returnedBlocks, spansOf, makers);
  // A block moved and not rewritten is tinted whole, its words as they read.
  const tinted = new Set(returnedBlocks);
  for (const block of moved?.size ? preview.blocks : []) {
    if (!moved!.has(block.id) || changes.get(block.id)?.some((part) => part.change)) continue;
    const text = textOf(block);
    changes.set(block.id, text ? [{ text }] : []);
    tinted.add(block.id);
  }
  return {
    changes,
    returnedBlocks: (restored || tinted.size ? tinted : undefined) as ReadonlySet<string> | undefined,
    moved: moved?.size ? { ids: moved, before: before.blocks } : undefined,
    rowChanges,
    renamedProperties: pageHistoryRenamedProperties(before.databases, preview.databases ?? []),
    changedDatabases: pageHistoryChangedDatabases(before.databases, preview.databases ?? [], rowChanges),
    changedValues: pageHistoryChangedValues(before.values, preview.values),
    removedFrom: preview.hasMore ? undefined : before.blocks.filter((block) => !databaseBlocks.has(block.id)),
    // The title's words as a block's are marked: those added on the
    // author's tint, those taken out struck through (Notion's, seen
    // 2026-11-13 and 2026-11-15, a title written and one added to). A page
    // made untitled with words outlines its name's placeholder as part of its
    // making (Notion's, seen 2026-11-30, two synthetic pages).
    titleParts: titleBefore !== titleAfter ? pageHistoryTextChanges(titleBefore, titleAfter, false, titleMakers)
      : sources.has("page_lock") || (before.versionId === "" && !titleAfter && preview.blocks.length > 0) ? [{ text: titleAfter }] : undefined,
  };
}

/** The version a preview is compared with: the entry before it, read whole or not. */
export type PageHistoryComparedVersion = {
  versionId: string;
  blocks: PageHistoryBlock[];
  databases: PageHistoryDatabase[];
  complete: boolean;
  title?: string;
  /** A database page's property values in that version. */
  values?: PageHistorySnapshotResponse["values"];
};

/**
 * What the oldest entry of a whole history is compared with: an empty page,
 * so everything it holds reads as added, as Notion's marks the entry that made
 * the page (seen 2026-10-01: its title outlined, its text and database rows
 * on the author's tint).
 */
export const pageHistoryEmptyVersion: PageHistoryComparedVersion = {
  versionId: "", blocks: [], databases: [], complete: true, title: "",
};
