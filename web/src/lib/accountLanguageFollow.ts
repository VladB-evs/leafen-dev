import { useEffect } from "react";
import {
  cacheLanguagePreference, i18next, isSelectableLanguagePreference, resolvedLanguageForPreference, switchLanguage,
} from "@/i18n";
import type { Session } from "@/types";
import { createAccountLanguageService } from "./accountLanguageService";
import { onAccountPreferencesChanged } from "./accountPreferencesEvents";
import { reloadWhenAtRest } from "./reloadAtRest";

/**
 * The account's language changed elsewhere — by the person's agent, on
 * another device or in another tab — moves this open page to it, as
 * choosing it in Settings here does: at once in place, kept for the loads
 * after, and then a reload once that takes nothing from the person, for what
 * a page draws only as it starts (2026-11-29: an agent set its person's
 * language to Hebrew, and their open app stayed in Korean until they
 * reloaded it). One the page reads already, this tab's own choice among
 * them, changes nothing.
 */
export function useAccountLanguageFollow(session: Session) {
  useEffect(() => {
    const controller = new AbortController();
    let reading = false;
    let again = false;
    const read = async () => {
      if (reading) {
        again = true;
        return;
      }
      reading = true;
      try {
        const state = await createAccountLanguageService(session).read(controller.signal);
        const preference = state.languagePreference;
        if (controller.signal.aborted || !state.languageOnboardingCompleted || !isSelectableLanguagePreference(preference)) return;
        cacheLanguagePreference(session.user.id, preference!);
        const language = resolvedLanguageForPreference(preference!);
        if (language === i18next.resolvedLanguage) return;
        await switchLanguage(language);
        reloadWhenAtRest({ shown: true, why: "account-language" });
      } catch {
        // Unread, the page stays as it is until the next change or load.
      } finally {
        reading = false;
        if (again && !controller.signal.aborted) {
          again = false;
          void read();
        }
      }
    };
    const stop = onAccountPreferencesChanged(() => void read());
    return () => {
      controller.abort();
      stop();
    };
  }, [session]);
}
