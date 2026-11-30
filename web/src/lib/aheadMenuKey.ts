import { useState } from "react";
import { useTranslation } from "react-i18next";

/**
 * The key of a menu drawn ahead and kept hidden (React's Activity): the
 * page's "…" menu (TopBarPageMenu) and a database row's (RowContextMenuSurface).
 * Each time it closes the next opening is a new menu; and one put away while
 * the screen's language changes is drawn again in the new one. Hidden, it
 * hears nothing — React puts its effects away with it, its words' own
 * subscription too — and its holder doesn't draw it again with each new
 * drawing of the bar or the view, so it kept the words it was drawn with:
 * a screen that followed the account's language, chosen in another window,
 * read every word in the new language but its page's menu, whose names
 * stayed in the old one for a screen reader. Shown, it follows the language
 * as the rest of the screen does.
 */
export function useAheadMenuKey(open: boolean): string {
  const { i18n } = useTranslation();
  const [round, setRound] = useState(0);
  const [was, setWas] = useState(open);
  const [drawnIn, setDrawnIn] = useState(i18n.language);
  if (was !== open) {
    setWas(open);
    if (!open) setRound((count) => count + 1);
  }
  if (!open && drawnIn !== i18n.language) setDrawnIn(i18n.language);
  return `${round}:${drawnIn}`;
}
