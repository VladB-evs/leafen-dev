import type { TFunction } from "i18next";
import { i18next } from "@/i18n";
import { countText } from "@/lib/i18n";

/**
 * A row's or a selection's words and characters, as a menu foot shows them:
 * each number takes its own plural ("1 word, 12 characters"), and the
 * language's own line sets the two side by side, each grouped as a count
 * ("1,234개의 단어, 4,935자", countText). The plain numbers go along too,
 * for a language whose line still names them.
 */
export function wordAndCharacterCounts(words: number, chars: number, t: TFunction = i18next.t): string {
  return t("blockHandle:footer.counts", {
    words: countText(words), chars: countText(chars),
    wordsText: t("blockHandle:footer.words", { count: words }),
    charactersText: t("blockHandle:footer.characters", { count: chars }),
  });
}
