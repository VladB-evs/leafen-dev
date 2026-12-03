import type { ContentGraph, GraphOperation, GraphView } from "@/contentGraph";
import { isDashboardWidget } from "@/lib/dashboardLayout";
import { dataSourceTitleShown, withDataSourceTitleShown } from "@/lib/databaseTitleSetting";
import { databaseBlockMembers, databaseBlockTabs } from "@/lib/nativeDataSourceManagement";

// A database's title setting is its own, written on each of its tabs
// (databaseTitleSetting.ts): every write of a view here goes through
// withDatabaseTitleFollowed, so a change of it on one tab is written to all
// the database's tabs at once — one step of the page's ⌘Z.

// The tabs of the database the view is a tab of: the block that owns it, or
// that holds its source. Where the graph has no such block, the views of its
// source it sits among.
function databaseTabsOf(graph: Pick<ContentGraph, "blocks" | "views">, view: GraphView) {
  const block = view.containerId ? graph.blocks.find(({ id }) => id === view.containerId)
    : graph.blocks.find((candidate) => candidate.type === "inline_database" && databaseBlockMembers(candidate).own.includes(view.dataSourceId));
  if (block) return databaseBlockTabs(block, graph.views);
  return graph.views.filter((other) => !isDashboardWidget(other) && (other.containerId ?? "") === (view.containerId ?? "")
    && (view.containerId ? true : other.dataSourceId === view.dataSourceId));
}

/**
 * The views to write for `given`: each as given and, where one shows its
 * source's title or hides it anew, every other tab of its database with it.
 */
export function withDatabaseTitleFollowed(graph: Pick<ContentGraph, "blocks" | "views">, given: readonly GraphView[]): GraphView[] {
  const written = new Map(given.map((view) => [view.id, view]));
  for (const view of given) {
    const stored = graph.views.find(({ id }) => id === view.id);
    if (!stored || isDashboardWidget(view) || dataSourceTitleShown(stored) === dataSourceTitleShown(view)) continue;
    for (const tab of databaseTabsOf(graph, stored)) {
      const current = written.get(tab.id) ?? tab, next = withDataSourceTitleShown(current, dataSourceTitleShown(view));
      if (next !== current) written.set(tab.id, next);
    }
  }
  return [...written.values()];
}

/**
 * A view's write as one of its database's settings changes: the views to
 * save (withDatabaseTitleFollowed) and the page's views with them in place.
 */
export function viewWriteFollowingTitle(graph: Pick<ContentGraph, "blocks" | "views">, view: GraphView) {
  const views = withDatabaseTitleFollowed(graph, [view]);
  const byId = new Map(views.map((item) => [item.id, item]));
  return {
    operations: views.map((item): GraphOperation => ({ kind: "upsertView", view: item })),
    apply: (current: readonly GraphView[]) => current.map((item) => byId.get(item.id) ?? item),
  };
}
