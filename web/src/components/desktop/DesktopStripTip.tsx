import { useMemo, useRef } from "react";
import { createPortal } from "react-dom";
import { popoverPlacementStyle, usePopoverPlacement } from "@/lib/popoverPlacement";
import type { StripTip } from "@/lib/desktopTabPage";
import { tipRequest } from "@/lib/tipPlacement";
import styles from "@/components/IconTipButton.module.css";

/**
 * The tip of the strip's button the pointer rests on (desktop/tab_strip_tips.js),
 * drawn by the shown page in its own dark tip, as Notion's app shows its tab
 * bar's over its page (its Windows app, 7.44.1): centred under the button and
 * 6px under it, which puts it on the strip's foot, the page's top; the name,
 * and the keys that do it too in the tip's gray on a line of their own, or
 * after the name on its line ("신규...", as Notion's).
 */
export function DesktopStripTip({ tip }: { tip: StripTip }) {
  const tipRef = useRef<HTMLSpanElement>(null);
  const anchor = useMemo(() => ({ left: tip.left, right: tip.right, top: tip.top, bottom: tip.bottom }), [tip]);
  const place = usePopoverPlacement(tipRef, () => tipRequest(anchor, "bottom", 6), [anchor], undefined, false);
  if (typeof document === "undefined") return null;
  return createPortal(
    // Shown while the page's chrome is away for typing too (data-typing, lib/typingFade.ts): a key written in the
    // page left Notion's tab bar's tip up as its bars went (its Windows app, seen twice 2026-12-04).
    <span ref={tipRef} className={styles.tip} style={{ ...popoverPlacementStyle(place), display: "block" }} role="tooltip"
      data-desktop-strip-tip>
      {tip.name}
      {tip.keys ? <span className={tip.line ? styles.tipNote : styles.tipKeys}>{tip.line ? ` ${tip.keys}` : tip.keys}</span> : null}
    </span>,
    document.body,
  );
}
