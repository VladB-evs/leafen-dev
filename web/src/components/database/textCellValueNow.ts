import { withCurrentPersonName } from "@/lib/peopleDirectory";
import type { DbProperty, Page, TextSpan } from "@/lib/types";
import { valueAsRead } from "./valueAsRead";

/**
 * A row's value as a view's filters, sorts and search, its charts, formulas
 * and rollups read it (valueAsRead), a title or text cell as the cell shows
 * it — not as it is edited, which keeps the words its spans spell: a person
 * mention in it by the person's name now, which follows their renames as the
 * mention's chip does (withCurrentPersonName), not the name it was written
 * with — prop("Note") of "Ask @Bo now" read "Ask @Bo now" after Bo was
 * renamed Bora while the cell showed "@Bora". The server's queries read it
 * so too (database_formula_mention_names.go, rowAsRead).
 */
export function textCellValueNow(row: Page, prop: DbProperty): unknown {
  if (prop.type === "title") return cellWordsNow(row.titleSpans, row.title);
  const value = valueAsRead(row, prop);
  return prop.type === "rich_text" ? cellWordsNow(row.propertySpans?.[prop.id], value) : value;
}

/** A title or text cell's words, each person mention in them by the person's name now; `value` where its spans name no one or no longer spell it. */
export function cellWordsNow(spans: readonly TextSpan[] | undefined, value: unknown): unknown {
  // Not by richTextCellModel's cellSpans: what draws cells stays out of the first screens' code.
  if (!spans?.some((span) => span.mention === "person") || spans.map((span) => span.text).join("") !== value) return value;
  return spans.map((span) => withCurrentPersonName(span).text ?? "").join("");
}
