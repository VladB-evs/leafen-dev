/** The order a language writes a day's year, month and day in. */
export type DayOrder = "ymd" | "mdy" | "dmy";

const orders = new Map<string, DayOrder>();

/**
 * The order a locale writes a numeric day in ("1.11.2026" dmy in German,
 * "2026/11/1" ymd in Japanese, "11/1/2026" mdy in English): the one rule a
 * typed day is read by, in a date field (readTypedDay) and a date mention.
 */
export function dayOrderOf(locale: string): DayOrder {
  let order = orders.get(locale);
  if (!order) {
    const parts = new Intl.DateTimeFormat(locale, { year: "numeric", month: "numeric", day: "numeric" }).formatToParts(new Date(2000, 10, 22));
    const written = parts.filter((part) => part.type === "year" || part.type === "month" || part.type === "day").map((part) => part.type[0]).join("");
    order = written === "ymd" || written === "dmy" ? written : "mdy";
    orders.set(locale, order);
  }
  return order;
}
