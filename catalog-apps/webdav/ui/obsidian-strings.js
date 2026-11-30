// The Obsidian migration screen's words, in the person's language: Leafen's
// catalogs carry them to the app (appScreens, context.words; screen-words.js).
import { sayWord } from "./screen-words.js";

const wordsOf = (context) => context?.words?.app?.obsidian ?? {};

/** The screen's plain words, by name (the loss labels a bundle carries among them). */
export function strings(context) {
  return wordsOf(context);
}

/** A word with its values, a counted one in its language's form for the count. */
export function say(context, key, values) {
  return sayWord(wordsOf(context), context?.locale, key, values);
}
