import type { FormatterModule } from "i18next";

// Single home for UI locale resolution. The native generation currently owns
// its translated labels through the document language instead of i18next, so
// formatting follows that same visible UI-language seam.
function activeLanguage(): string {
  if (typeof document !== "undefined" && document.documentElement.lang) {
    return document.documentElement.lang;
  }
  return typeof navigator !== "undefined" ? navigator.language : "en";
}

export function isKoreanLocale(): boolean {
  return activeLanguage().toLowerCase().startsWith("ko");
}

// BCP-47 locale for DISPLAY-ONLY Intl formatting. It follows the active UI
// language rather than the browser/OS locale, so dates, numbers and currencies
// do not switch language underneath otherwise translated UI; a line written
// in a language of its own (a translation's `lng`) passes that language.
function activeIntlLocale(language = activeLanguage()): string {
  const normalized = language.trim().replaceAll("_", "-");
  const base = normalized.split("-", 1)[0]?.toLowerCase();
  if (base === "ko") return "ko-KR";
  if (base === "en") return "en-US";
  try {
    return onGregorianMonths(Intl.getCanonicalLocales(normalized)[0] ?? "en-US");
  } catch {
    return "en-US";
  }
}

// Dates are drawn on the Gregorian months in every language — a date picker's
// month, a calendar view's weeks, a timeline's month heads — as Notion draws
// them, so a date is written in the language's own calendar only where that
// calendar counts those same months: Notion's Thai writes the Buddhist era on
// them ("24 พฤศจิกายน 2569", its picker "พ.ย. 2569", its calendar view
// "ธันวาคม 2569"; seen 2026-11-29). Persian's Solar Hijri, Intl's default for
// "fa", counts months of its own — written on Gregorian grids it headed a
// November "آذر ۱۴۰۵" and chose the 24th under a field reading "۱۴۰۵/۹/۳" —
// so such a language writes its dates in the Gregorian calendar, in its own
// words and digits ("۲۴ نوامبر ۲۰۲۶").
const GREGORIAN_MONTH_CALENDARS = new Set(["gregory", "iso8601", "buddhist"]);
const gregorianMonthLocales = new Map<string, string>();

function onGregorianMonths(locale: string): string {
  let found = gregorianMonthLocales.get(locale);
  if (found === undefined) {
    found = locale;
    try {
      if (!GREGORIAN_MONTH_CALENDARS.has(new Intl.DateTimeFormat(locale).resolvedOptions().calendar)) {
        found = new Intl.Locale(locale, { calendar: "gregory" }).toString();
      }
    } catch {
      // A locale Intl can't take as one stays as it is.
    }
    gregorianMonthLocales.set(locale, found);
  }
  return found;
}

export function activeDateLocale(): string {
  return activeIntlLocale();
}

export function activeNumberLocale(): string {
  return activeIntlLocale();
}

/**
 * The locale for the figures Notion writes in the language's own digits.
 * Notion's Arabic (seen 2026-11-19) writes a menu foot's last edit and its
 * word and character counts ("اليوم الساعة ٩:٤٥ ص", "١٨ من الكلمات"), a
 * calendar month's first day ("١ نوفمبر"), a percent or currency value
 * ("٢٥٪؜", "‏١٬٢٣٤٫٥٠ US$") and the version history's change count in
 * Arabic-Indic digits, and keeps Western digits everywhere else — dates and
 * times in values, mentions, pickers, the timeline and the history list,
 * "… ago" times, other counts and grid numbers — which activeDateLocale
 * writes. Its other languages write the same digits in both, so this is that
 * locale.
 */
export function activeOwnDigitsLocale(): string {
  const locale = activeIntlLocale();
  return locale.split("-", 1)[0] === "ar" ? new Intl.Locale(locale, { numberingSystem: "arab" }).toString() : locale;
}

const ownDigitSets = new Map<string, { digits: readonly string[]; group: string } | null>();

/**
 * `text` with its Western digits written in activeOwnDigitsLocale's digits,
 * a count's thousands comma (countText) with them in that locale's own mark
 * ("1,234" "١٬٢٣٤", as Intl writes it).
 */
export function ownDigits(text: string): string {
  const locale = activeOwnDigitsLocale();
  let own = ownDigitSets.get(locale);
  if (own === undefined) {
    const format = new Intl.NumberFormat(locale);
    const digits = Array.from({ length: 10 }, (_, digit) => format.format(digit));
    const group = format.formatToParts(1000000).find((part) => part.type === "group")?.value ?? ",";
    own = digits.every((digit, index) => digit === String(index)) ? null : { digits, group };
    ownDigitSets.set(locale, own);
  }
  if (!own) return text;
  const { digits, group } = own;
  return text.replace(/(?<=[0-9]),(?=[0-9]{2,3}(?![0-9]))/g, group).replace(/[0-9]/g, (digit) => digits[Number(digit)]);
}

const countFormats = new Map<string, Intl.NumberFormat>();

/**
 * A count as a line says it: in Western digits, grouped as the line's
 * language groups a number ("1,234개의 단어"; German's "1.234", Hindi's
 * "12,345" by Intl). Notion writes the counts in its lines by the language
 * alone — a menu foot's word and character counts kept "1,236개의 단어" and
 * "400개의 단어, 1,599자" with the account's "숫자 형식" set to
 * 1.000.000,00, while the same page's number values read "1.234,5" and
 * "US$2.500,50" (seen 2026-11-30 in two tabs) — so that format reaches a
 * number value only (formatNumberValue), never a count, and the browser's
 * own locale neither. Its Arabic writes its other counts in Western digits
 * too; a menu foot puts its own digits over them (ownDigits).
 */
export function countText(count: number, language?: string): string {
  const locale = activeIntlLocale(language);
  let format = countFormats.get(locale);
  if (!format) {
    format = new Intl.NumberFormat(new Intl.Locale(locale, { numberingSystem: "latn" }).toString());
    countFormats.set(locale, format);
  }
  return format.format(count);
}

/**
 * The translation catalogs' one way of writing a count: a line's `{{count}}`,
 * the number its plural is chosen by, written as countText writes it in the
 * line's language; every other value goes in as it was given (a count under
 * another name is given as countText already). It stands in for i18next's
 * own formatter, which reads only a named format ("{{value, number}}") the
 * catalogs never write, and i18next asks it for each of a line's values
 * (interpolation.alwaysFormat).
 */
export const countFormatter: FormatterModule = {
  type: "formatter",
  init() {},
  add() {},
  addCached() {},
  format: (value, _format, language, options) =>
    options?.interpolationkey === "count" && typeof value === "number" && Number.isFinite(value) ? countText(value, language) : value,
};
