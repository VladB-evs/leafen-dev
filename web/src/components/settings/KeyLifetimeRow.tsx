import { useTranslation } from "react-i18next";
import { AppSelect } from "@/components/AppSelect";
import { activeDateLocale } from "@/lib/i18n";
import { keyLifetimeOffered, keyLifetimesWithin } from "@/lib/heldKeyDays";
import { personalAccessTokenExpiry, type PersonalAccessTokenLifetime } from "@/lib/personalAccessTokens";
import styles from "./DeveloperSettings.module.css";

/** Each lifetime's word, as Notion's menu names them. */
export const KEY_LIFETIME_KEYS: Record<PersonalAccessTokenLifetime, string> = {
  "7d": "personalAccessTokenLifetime7d",
  "30d": "personalAccessTokenLifetime30d",
  "90d": "personalAccessTokenLifetime90d",
  "180d": "personalAccessTokenLifetime180d",
  "1y": "personalAccessTokenLifetime1y",
};

/**
 * The day a key made now with this lifetime ends, as the person reads dates:
 * sooner where an organization holds keys to `heldDays`, as the server ends it.
 */
export function keyLifetimeEnd(lifetime: PersonalAccessTokenLifetime, heldDays = 0) {
  const ends = personalAccessTokenExpiry(lifetime);
  if (heldDays > 0) {
    const held = new Date();
    held.setDate(held.getDate() + heldDays);
    if (held < ends) ends.setTime(held.getTime());
  }
  return new Intl.DateTimeFormat(activeDateLocale(), { dateStyle: "long" }).format(ends);
}

/**
 * The expiry row of Notion's "새 개인 액세스 토큰" (seen 2026-10-02 and
 * 2026-11-13): "만료일" over the day the key ends, and the small "1년 ⌄" at
 * the row's end. Agent keys take the same lifetimes, so their windows share
 * it. Where an organization holds keys to fewer days, only the lifetimes
 * within them are offered (lib/heldKeyDays).
 */
export function KeyLifetimeRow({ value, onChange, heldDays = 0 }: {
  value: PersonalAccessTokenLifetime;
  onChange(lifetime: PersonalAccessTokenLifetime): void;
  heldDays?: number;
}) {
  const { t } = useTranslation("workspaceSettingsDialog");
  // One chosen beyond the organization's days reads as the longest within them, as it is made.
  const shown = keyLifetimeOffered(value, heldDays);
  return (
    <div className={styles.expiryRow} data-key-lifetime={shown}>
      <span className={styles.expiryText}>
        <span className={styles.fieldLabel}>{t("personalAccessTokenExpiryLabel")}</span>
        <span className={styles.fieldNote}>{t("personalAccessTokenExpiryNote", { date: keyLifetimeEnd(shown, heldDays) })}</span>
      </span>
      <AppSelect look="value" plain="ticked" className={styles.expiryChoice} menuWidth={180} menuGap={8} menuAlign="end"
        aria-label={t("personalAccessTokenExpiryLabel")} value={shown}
        onChange={(event) => onChange(event.target.value as PersonalAccessTokenLifetime)}>
        {keyLifetimesWithin(heldDays).map((lifetime) => (
          <option key={lifetime} value={lifetime}>{t(KEY_LIFETIME_KEYS[lifetime])}</option>
        ))}
      </AppSelect>
    </div>
  );
}
