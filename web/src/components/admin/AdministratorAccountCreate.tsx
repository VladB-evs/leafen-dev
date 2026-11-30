import type { FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { SettingField } from "./AdministratorSettingRows";
import styles from "./AdministratorSettingsPage.module.css";
import { administratorUserStyles as userStyles } from "./administratorUserManagementStyles";

/**
 * The server's users screen's form for a new account (POST /admin/accounts): its email and name, under a line saying
 * whom such an account is for — someone of the team, who chooses a password at its first link — and how a guest or
 * an outside partner comes in by a name alone instead, with no password (a page's guest invite link, a workspace's
 * invitation by name), so the account isn't taken for the one way in (internal/app/people_way_in_notes.go says the
 * same to agents). Its state stays with the list (AdministratorUserManagement.tsx).
 */
export function AdministratorAccountCreate({ email, name, onEmail, onName, busy, emailError, onCancel, onSubmit }: {
  email: string;
  name: string;
  onEmail(value: string): void;
  onName(value: string): void;
  busy: boolean;
  /** The refusal of an email already in use, said under its field. */
  emailError: string;
  onCancel(): void;
  onSubmit(event: FormEvent): void;
}) {
  const { t } = useTranslation("serverConsole");
  return (
    <form className={`${styles.settingRows} ${userStyles.accountCreate}`} onSubmit={onSubmit} data-administrator-user-create>
      <p className={styles.settingNote} data-administrator-user-create-note>{t("users.createNote")}</p>
      <SettingField title={t("users.email")} error={emailError}>
        <input value={email} type="email" autoComplete="off" autoFocus aria-label={t("users.newEmail")} onChange={(event) => onEmail(event.target.value)} disabled={busy} />
      </SettingField>
      <SettingField title={t("users.name")}>
        <input value={name} autoComplete="off" aria-label={t("users.newName")} onChange={(event) => onName(event.target.value)} disabled={busy} />
      </SettingField>
      <div className={styles.settingEnd}>
        <button type="button" className={styles.secondaryButton} onClick={onCancel}>{t("common:actions.cancel")}</button>
        <button type="submit" className={styles.primaryButton} disabled={busy || !email.trim() || !name.trim()}>{t("users.create")}</button>
      </div>
    </form>
  );
}
