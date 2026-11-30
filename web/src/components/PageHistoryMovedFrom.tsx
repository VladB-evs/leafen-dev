import type { CSSProperties, MouseEvent } from "react";
import { useTranslation } from "react-i18next";
import { ArrowLineDownIcon } from "@/icons/leafen";
import styles from "./PageHistoryMovedFrom.module.css";

/**
 * The line a version's preview draws where a block it moved stood
 * (pageHistoryMoves.ts): pressed anywhere, it goes to the block.
 */
export function PageHistoryMovedFrom({ blockId, style }: { blockId: string; style: CSSProperties }) {
  const { t } = useTranslation("updatesPanel");
  const show = (event: MouseEvent<HTMLButtonElement>) => {
    event.currentTarget.closest("article")?.querySelector(`[data-history-block="${CSS.escape(blockId)}"]`)
      ?.scrollIntoView({ block: "nearest" });
  };
  return (
    <div className={styles.line} style={style}>
      <button type="button" className={styles.press} data-history-moved-from={blockId} onClick={show}>
        <ArrowLineDownIcon size="small" className={styles.icon} aria-hidden="true" />
        <span className={styles.label}>{t("versions.movedContent")}</span>
        <span className={styles.go}>{t("versions.movedShow")}</span>
      </button>
    </div>
  );
}
