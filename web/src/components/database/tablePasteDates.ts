import { readCSVExportEndTime } from "@/lib/csvExportDates";
import { csvColumnDayOrder, readCSVImportDate } from "@/lib/csvImportModel";
import { dayOrderOf } from "@/lib/dayOrder";
import { activeDateLocale } from "@/lib/i18n";
import { dateKey, parseDateDraftIn, withDateRange } from "./dateUtils";

/**
 * Whether a date column a paste writes reads its days of two numbers
 * ("05/11/2026") day first, decided once for the column from every cell
 * pasted into it by the rule a CSV import reads a date column by
 * (csvColumnDayOrder): a cell only one order makes a day of settles the
 * column; when every such cell fits both, the property's format
 * (day/month/year, month/day/year), else the order the screen writes a day
 * in. Notion's paste reads each cell on its own, month first and day first
 * only where month first can't be — 05/11/2026 May 11 beside 15/11/2026
 * November 15, its day/month/year property alike (seen 2026-11-29, two tabs)
 * — so a column written day first lands half its days in the wrong month
 * without a word; here a column of one order reads as that order.
 */
export function pastedDateColumnDayFirst(cells: readonly string[], dateFormat?: string): boolean {
  return csvColumnDayOrder(cells, dateFormat, dayOrderOf(activeDateLocale()) === "dmy").dayFirst;
}

/**
 * A pasted date cell's value, a range's two ends ("→") read one by one: a
 * day, or a day and time, as an import reads one (readCSVImportDate — a day
 * of two numbers in its column's order, a 24- or 12-hour time kept to the
 * minute, as Notion's paste keeps "05/11/2026 14:00" at 14:00, seen
 * 2026-11-29 in two tabs), else a day as the property's date field reads
 * one (parseDateDraftIn: its format's shape, the language's words, "내일").
 * An end written as its time alone is on its start's day, as a cell's copy
 * and an export write such a range ("… 오후 2:00 → 오후 4:30"). Null when its
 * start reads as neither.
 */
export function pastedDateValue(text: string, dateFormat: string | undefined, dayFirst: boolean): unknown {
  const end = (part: string) => readCSVImportDate(part, dayFirst) ?? dateKey(parseDateDraftIn(part, dateFormat));
  const [first = "", last = ""] = text.split(/\s*→\s*/u);
  const start = end(first);
  return start ? withDateRange(null, start, last ? readCSVExportEndTime(last, start) ?? end(last) : "") : null;
}
