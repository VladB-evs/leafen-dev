import type { GraphProperty, GraphView, GraphViewType } from "@/contentGraph";
import { tableConfigAfterAdd } from "./tablePropertyMenuModel";

/**
 * The layouts whose settings' "새 속성" puts the property it makes into the
 * view, as Notion's do (seen 2026-11-30 in two tabs: a table, a list, a
 * board, a gallery, a calendar and a timeline's bars alike).
 */
const LAYOUTS_LISTING_MADE = new Set<GraphViewType>(["table", "list", "board", "gallery", "calendar", "timeline"]);

/**
 * The view a property was made from through its settings' "새 속성", with
 * that property last among its properties and shown, whatever the view's
 * layout and whether or not it kept an order before: Notion's view then lists
 * every property it had, where it showed it, and the new one after them all
 * (seen 2026-11-30: "이름 · Banana · Kiwi · Mango · Aardvark" in a table
 * never touched, where "Aardvark" alone would have come right after the
 * title; "이름 · Apple(숨김) · … · Zebra(숨김) · Aardvark" in a list), as a
 * table's head "+" lists it (tableConfigAfterAdd). The database's other
 * views are left as they are, the new property following what they list by
 * name (viewPropertyOrder.ts). None for a layout not seen doing so.
 */
export function viewShowingMadeProperty(view: GraphView, properties: readonly GraphProperty[], made: GraphProperty): GraphView | undefined {
  if (!LAYOUTS_LISTING_MADE.has(view.type)) return undefined;
  // An older imported gallery lists what its cards show without a list yet, and shows none (visibleViewProperties).
  const config = view.type === "gallery" && view.config.notionPropertySettings !== undefined && !Array.isArray(view.config.visibleProperties)
    ? { ...view.config, visibleProperties: [] } : view.config;
  const withMade = [...properties.filter((property) => property.id !== made.id), made];
  return { ...view, config: tableConfigAfterAdd(config, withMade, made.id) };
}
