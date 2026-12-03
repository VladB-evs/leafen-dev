import { useTranslation } from "react-i18next";
import styles from "../AuthGate.module.css";
import type { AuthGateStep } from "./AuthGateScreen";

/**
 * "Forgot your password?" on a server that sends no mail, where no reset
 * link can go: first the ways in that take no password and end nothing — a
 * code from another logged-in device, an agent connected to the account —
 * each a press away, then the administrator's reset, which ends every
 * sign-in and agent connection the account has and so comes last. That
 * reset is the same for every account, so no account is named.
 */
export function ResetWithoutMail({ busy, switchStep, back }: { busy: boolean; switchStep: (step: AuthGateStep) => void; back: () => void }) {
  const { t } = useTranslation("authGate");
  return (
    <div className={styles.form} data-reset-without-mail>
      <div className={styles.notice}>
        <strong>{t("forgotPasswordTitle")}</strong>
        <p>{t("forgotPasswordNoMail")}</p>
      </div>
      <button className={styles.primary} type="button" onClick={() => switchStep("device-code")} disabled={busy} data-reset-without-mail-code>
        {t("enterCode")}
      </button>
      <button className={styles.secondary} type="button" onClick={() => switchStep("agent")} disabled={busy} data-reset-without-mail-agent>
        {t("agentSignIn")}
      </button>
      <p className={`${styles.fieldHelp} ${styles.centered}`} data-reset-without-mail-administrator>{t("forgotPasswordNoMailAdministrator")}</p>
      <button className={styles.linkButton} type="button" onClick={back} disabled={busy}>
        {t("back")}
      </button>
    </div>
  );
}
