import type { ReactNode } from "react";
import css from "./FirstSetup.module.css";

/**
 * A first run step's small "나중에" with what skipping costs under it, at the
 * step's end — the agents step and the outside-address step alike. On the
 * first run's window it also stays at the window's foot while the step's end
 * is out of sight: under their moving examples both stood below the fold of
 * a 1440×723 window (2026-12-02), and the way past a step is to be seen
 * without scrolling. Where the step is drawn elsewhere (`screen` false:
 * Settings' dialog shows the address step), it is the caller's own block
 * (`className`), where it stands.
 */
export function FirstRunLater({ screen = true, className, children }: {
  /** On the first run's window. */
  screen?: boolean;
  /** The block's class where it is not on the first run's window. */
  className?: string;
  children: ReactNode;
}) {
  if (!screen) return <div className={className}>{children}</div>;
  return (
    <div className={css.screenLater} data-first-run-later>
      <div className={css.laterFoot}>{children}</div>
    </div>
  );
}
