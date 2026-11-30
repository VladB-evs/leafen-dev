import type { TFunction } from "i18next";
import { i18next } from "@/i18n";

// The language product error words are said in: the page's, or, while a
// screen drawn in a language of its own says a failure, that one
// (productErrorsIn). A step that reads in the language being chosen on it
// says its red line in it too, before the page has moved there.
let speaking: TFunction | null = null;

/** The t product error words are said with now: every word of a failure's line goes through it. */
export function productErrorWords(): TFunction {
  return speaking ?? i18next.t;
}

/** A product error text from the productErrors catalog, in the language it is said in. */
export function productErrorText(key: string): string {
  return String(productErrorWords()(`productErrors:${key}`));
}

/** What `say` makes, every product error word in it said with `t` (none: the page's language). */
export function productErrorsIn<T>(t: TFunction | undefined, say: () => T): T {
  if (!t) return say();
  const before = speaking;
  speaking = t;
  try {
    return say();
  } finally {
    speaking = before;
  }
}
