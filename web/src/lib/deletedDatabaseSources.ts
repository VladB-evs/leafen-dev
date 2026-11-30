import type { ContentGraph, GraphBlock, GraphDataSource } from "@/contentGraph";
import { databaseBlockMembers } from "./nativeDataSourceManagement";

/**
 * A database deleted from its page keeps its sources in the page's graph —
 * what its linked views there read, and what an undo of its deletion shows
 * again at once — read as in the trash until it comes back, as the server
 * reads them (content_graph_trashed_database.go): no list of the page's
 * databases offers it alive. Until the page was read again, a new relation's
 * list still offered the database just deleted. Brought back — an undo, a
 * redo of its making, a paste of it — its sources read alive again, but for
 * one its database keeps in the trash where it stands (trashedDataSourceIds).
 *
 * `gone` and `back` are the database blocks a change takes off the page and
 * puts on it; a source a block still on the page owns stays as it is, as one
 * a change moves into a new block does.
 */
export function withDatabaseSourcesTrashedAsShown(
  graph: ContentGraph, gone: readonly GraphBlock[], back: readonly GraphBlock[],
): ContentGraph {
  const trashed = new Set(gone.filter(isDatabase).flatMap((block) => databaseBlockMembers(block).own));
  const alive = new Set(back.filter(isDatabase).flatMap((block) => {
    const kept = Array.isArray(block.content.trashedDataSourceIds) ? block.content.trashedDataSourceIds : [];
    return databaseBlockMembers(block).own.filter((id) => !kept.includes(id));
  }));
  if (!trashed.size && !alive.size) return graph;
  if (trashed.size) {
    for (const block of graph.blocks) {
      if (isDatabase(block)) for (const id of databaseBlockMembers(block).own) trashed.delete(id);
    }
  }
  let changed = false;
  const dataSources = graph.dataSources.map((source): GraphDataSource => {
    if (trashed.has(source.id) && source.sourceInTrash !== true) {
      changed = true;
      return { ...source, sourceInTrash: true };
    }
    if (alive.has(source.id) && source.sourceInTrash === true) {
      changed = true;
      const shown = { ...source };
      delete shown.sourceInTrash;
      return shown;
    }
    return source;
  });
  return changed ? { ...graph, dataSources } : graph;
}

/** The same, for a graph read after another: the database blocks it no longer holds, and those it holds anew. */
export function withDeletedDatabaseSourcesMarked(before: ContentGraph, after: ContentGraph): ContentGraph {
  const was = new Map(before.blocks.filter(isDatabase).map((block) => [block.id, block]));
  const now = new Map(after.blocks.filter(isDatabase).map((block) => [block.id, block]));
  if (!was.size && !now.size) return after;
  const gone = [...was.values()].filter((block) => !now.has(block.id));
  const back = [...now.values()].filter((block) => !was.has(block.id));
  return withDatabaseSourcesTrashedAsShown(after, gone, back);
}

function isDatabase(block: GraphBlock) {
  return block.type === "inline_database";
}
