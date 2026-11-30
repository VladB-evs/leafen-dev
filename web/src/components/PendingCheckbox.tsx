import type { InputHTMLAttributes } from "react";
import { SwitchInput } from "@/components/Switch";
import { usePendingChoice } from "@/lib/pendingChoice";
import styles from "./PendingCheckbox.module.css";

/**
 * A checkbox whose change its screen saves on the server, as an app's
 * settings are: pressed, it shows the new state at once, locked in the
 * dimmed look of a control that waits (aria-busy) until the screen has the
 * answer — the server's, or a person's approval it waits on — so a press
 * meanwhile goes nowhere and the change is made once; free again, it shows
 * what its screen holds: the change, or where it was when the change
 * failed. After ten seconds without an answer it says so under it, as
 * switches and choices do (lib/pendingChoice.ts, lib/switchTurns.ts).
 * 2026-11-29: the vault's "open without signing in" turned on only seconds
 * after the press, with nothing showing meanwhile, and a second press
 * turned it off again. A checkbox drawn as the switch (`look="switch"`, the
 * form's SwitchInput) does the same; a button drawn as one has
 * lib/switchTurns.ts.
 */
export function PendingCheckbox({ checked, busy, onChange, disabled, look, ...rest }: {
  /** What the screen holds now. */
  checked: boolean;
  /** Whether the screen waits on a change — this one's or another's from the same place. */
  busy: boolean;
  /** Starts the change; the screen locks (busy) until its answer. */
  onChange(next: boolean): void;
  /** "switch": drawn as the switch (SwitchInput) rather than a box. */
  look?: "switch";
} & Omit<InputHTMLAttributes<HTMLInputElement>, "type" | "checked" | "onChange">) {
  const pending = usePendingChoice(checked, busy);
  const waiting = busy && pending.shown !== checked;
  const input = {
    ...rest, checked: pending.shown, disabled: busy || disabled, "aria-busy": waiting || undefined,
    "data-pending": waiting ? (pending.shown ? "on" : "off") : undefined,
    onChange: (event: { target: HTMLInputElement }) => { pending.pick(event.target.checked); onChange(event.target.checked); },
  };
  return (
    <span className={styles.box} data-look={look} data-waiting-note={pending.note}>
      {look === "switch" ? <SwitchInput {...input} /> : <input type="checkbox" {...input} />}
    </span>
  );
}
