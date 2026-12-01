import { type FormEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { thisWindowKey } from "@/lib/thisWindowWords";
import styles from "../AuthGate.module.css";

/** How many digits the number an agent's approval gives has (agent_sign_in_number.go). */
export const AGENT_SIGN_IN_NUMBER_LENGTH = 6;

/**
 * The step's last part, once an agent approved the code: the six-digit
 * number the approval gave the agent goes in here, and only then does this
 * browser — or Leafen's app — sign in. The agent types it itself where it
 * opened this screen; otherwise the person, to whom it showed the number
 * with this device's name. The field is the code sign-in's field: a label,
 * the field taking a paste ("123 456" and "123-456" read as 123456) and a
 * one-time code the system fills in, and "계속".
 */
export function AgentSignInNumber({ busy, minutes, wrongTries, submit }: {
  busy: boolean;
  /** Whole minutes left for the number, on the server's clock. */
  minutes: number;
  /** After a wrong number, how many more may be tried; 0 before any. */
  wrongTries: number;
  submit(number: string): void;
}) {
  const { t } = useTranslation(["authGate"]);
  const [number, setNumber] = useState("");
  const send = (event: FormEvent) => {
    event.preventDefault();
    if (number.length === AGENT_SIGN_IN_NUMBER_LENGTH) submit(number);
  };
  // The title and its line lead the step, as every step's do; the field and its button are the form.
  return (<>
    <div className={styles.notice}>
      <strong>{t("authGate:agentSignInNumberTitle")}</strong>
      {/* "이 브라우저가" or, in Leafen's own app window, "이 앱이" (thisWindowWords.ts). */}
      <p>{t(thisWindowKey("authGate:agentSignInNumberBody", "authGate:agentSignInNumberBodyApp"))}</p>
    </div>
    <form className={styles.form} noValidate onSubmit={send} data-agent-sign-in-number>
      <label className={styles.label} htmlFor="auth-agent-sign-in-number">{t("authGate:agentSignInNumberLabel")}</label>
      <input
        id="auth-agent-sign-in-number"
        className={styles.input}
        inputMode="numeric"
        autoComplete="one-time-code"
        value={number}
        onChange={(event) => setNumber(event.target.value.replace(/\D/gu, "").slice(0, AGENT_SIGN_IN_NUMBER_LENGTH))}
        placeholder="123456"
        disabled={busy}
        autoFocus
        required
        aria-invalid={wrongTries > 0 || undefined}
        aria-describedby={wrongTries > 0 ? "auth-agent-sign-in-number-wrong" : undefined}
      />
      {wrongTries > 0 ? (
        <p id="auth-agent-sign-in-number-wrong" className={styles.error} role="alert" aria-live="assertive">
          {t("authGate:agentSignInNumberWrong", { count: wrongTries })}
        </p>
      ) : null}
      <button className={styles.primary} type="submit" disabled={busy || number.length !== AGENT_SIGN_IN_NUMBER_LENGTH}>
        {t("authGate:continue")}
      </button>
      <p className={`${styles.fieldHelp} ${styles.centered}`} role="status" aria-live="polite">
        {t("authGate:agentSignInNumberWaiting", { count: minutes })}
      </p>
    </form>
  </>);
}
