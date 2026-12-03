import { useEffect, useRef } from "react";
import { promisesReadAgain } from "./settingsErrors";
import { onUncertainWritesSettled } from "./uncertainWrites";

/**
 * A screen's words that promised it reads again once the server answers
 * (promisesReadAgain) go as that read is made: the server answered after the
 * change sent without its answer, and the screen shows what it holds — its
 * list read again, a make found there and gone on with, a restore's state —
 * as the settings window's notice goes then (useSettingsReadAgain). Left,
 * they still said the screen was waiting once it had read: the history's
 * bookmarks, a connection or webhook the list read again didn't hold, the
 * secrets typed for a restore. A refusal's reason, or words asking to try
 * again, stay. The share window takes its words away as its own read lands
 * (TopBarShare.tsx).
 */
export function usePromiseKeptOnReadAgain(shown: string | null | undefined, unsay: () => void) {
  const latest = useRef({ shown, unsay });
  latest.current = { shown, unsay };
  useEffect(() => onUncertainWritesSettled(() => {
    if (promisesReadAgain(latest.current.shown)) latest.current.unsay();
  }), []);
}
