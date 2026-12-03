import type { GraphView } from "@/contentGraph";

type Record_ = Record<string, unknown>;

const recordOf = (value: unknown): Record_ | null =>
  value !== null && typeof value === "object" && !Array.isArray(value) ? value as Record_ : null;

/**
 * A filter as this app reads it: a date relative to today in this day, week,
 * month or year names no count, as the screen's own keeps it — one an agent's
 * view language wrote with a count read as this week, matching no row.
 */
function filterRead(value: unknown): unknown {
  const filter = recordOf(value);
  const relative = recordOf(filter?.value);
  if (!filter || filter.operator !== "relative_to_today" || relative?.direction !== "this" || !("count" in relative)) return value;
  const { count: _count, ...rest } = relative;
  return { ...filter, value: rest };
}

/** A group's filters and groups as lists, each read so; null for what is no group. */
function groupRead(value: unknown): Record_ | null {
  const group = recordOf(value);
  if (!group) return null;
  const filters = Array.isArray(group.filters) ? group.filters : [];
  const groups = Array.isArray(group.groups) ? group.groups : [];
  const readFilters = filters.map(filterRead);
  const readGroups = groups.map(groupRead).filter((child): child is Record_ => child !== null);
  const same = group.filters === filters && group.groups === groups
    && readFilters.every((filter, index) => filter === filters[index]) && readGroups.every((child, index) => child === groups[index]);
  return same ? group : { ...group, filters: readFilters, groups: readGroups };
}

/**
 * A view's settings as this app reads them from what the server keeps,
 * whoever wrote them: each filter group's filters and groups as lists — an
 * agent's OR, written as a group of groups alone, kept "filters": null, and
 * every screen of its database failed to open — and a date filter on this
 * day, week, month or year without a count (filterRead). The same settings
 * when there is nothing to read otherwise. A view change names the view as
 * read so, and the server reads the kept one the same way before comparing
 * the two (internal/app/database_view_config_read.go); the two change
 * together.
 */
export function viewConfigRead<Config>(config: Config): Config {
  const record = recordOf(config);
  if (!record) return config;
  let next: Record_ | null = null;
  const set = (key: string, value: unknown) => { if (value !== record[key]) (next ??= { ...record })[key] = value; };
  if (record.filterGroup !== undefined) set("filterGroup", groupRead(record.filterGroup) ?? undefined);
  if (Array.isArray(record.filters)) {
    const filters = record.filters.map(filterRead);
    if (filters.some((filter, index) => filter !== (record.filters as unknown[])[index])) set("filters", filters);
  }
  if (Array.isArray(record.quickFilters)) {
    const quick = record.quickFilters.map((term) => recordOf(term) && "conjunction" in (term as Record_) ? groupRead(term) ?? term : filterRead(term));
    if (quick.some((term, index) => term !== (record.quickFilters as unknown[])[index])) set("quickFilters", quick);
  }
  return (next ?? record) as Config;
}

/** Views with their settings read so (viewConfigRead); the same list when none changes. */
export function viewsRead<View extends Pick<GraphView, "config">>(views: View[]): View[] {
  let changed = false;
  const read = views.map((view) => {
    const config = viewConfigRead(view.config);
    if (config === view.config) return view;
    changed = true;
    return { ...view, config };
  });
  return changed ? read : views;
}
