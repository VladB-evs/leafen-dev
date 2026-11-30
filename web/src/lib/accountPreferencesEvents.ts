// The person's own preferences changed elsewhere — their language or their
// display preferences, by their agent, on another device or in another tab —
// while their screen is open: its change socket says so
// (useWorkspaceChangeFollow.ts; account_preferences_follow.go), or the screen
// comes back in view with what it may have missed, and what shows them reads
// them again (accountLanguageFollow.ts, displayPreferences.ts).

const ACCOUNT_PREFERENCES_CHANGED_EVENT = "leafen:account-preferences-changed";

/** Says the person's preferences may have changed elsewhere. */
export function announceAccountPreferencesChanged() {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new Event(ACCOUNT_PREFERENCES_CHANGED_EVENT));
}

/** Hears that the person's preferences may have changed elsewhere, until the returned stop. */
export function onAccountPreferencesChanged(listener: () => void): () => void {
  if (typeof window === "undefined") return () => {};
  window.addEventListener(ACCOUNT_PREFERENCES_CHANGED_EVENT, listener);
  return () => window.removeEventListener(ACCOUNT_PREFERENCES_CHANGED_EVENT, listener);
}
