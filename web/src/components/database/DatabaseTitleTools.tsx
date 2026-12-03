"use client";

import { createContext, useContext } from "react";
import { DotsHorizontal, Plus } from "@/icons/leafen";
import styles from "./databaseSheet";
import own from "./DatabaseTitleTools.module.css";

/**
 * Where a database with several tabs puts its title's "⋯": a slot its view
 * (DatabaseView) hands the title it shows over the tabs, filled by the tabs
 * (DatabaseViewTabs). None where its view gives none.
 */
export const DatabaseTitleToolsSlotContext = createContext<((slot: HTMLSpanElement | null) => void) | null>(null);

/** The title's place for its "⋯", right after its name. */
export function DatabaseTitleToolsSlot() {
  const setSlot = useContext(DatabaseTitleToolsSlotContext);
  return setSlot ? <span ref={setSlot} className={own.slot} data-title-tools-slot /> : null;
}

/**
 * Over a database's title, while the pointer is on it: "+" adds a view where
 * the one view's tools stand in the title row, and "⋯" ("컬렉션 작업") opens
 * the title's actions, a database of one tab or several alike (Notion's, seen
 * 2026-10-10 and 2026-12-02).
 */
export function DatabaseTitleTools({ addLabel, actionsLabel, addOpen, actionsOpen, onAdd, onActions }: {
  addLabel: string;
  actionsLabel: string;
  addOpen: boolean;
  actionsOpen: boolean;
  /** Absent with several tabs: their row has its own "+". */
  onAdd?(opener: HTMLElement): void;
  onActions(opener: HTMLElement): void;
}) {
  return (
    <div className={styles.viewTitleTools} data-view-title-tools>
      {onAdd ? (
        <button type="button" className={styles.viewTitleTool} aria-label={addLabel} aria-haspopup="dialog"
          aria-expanded={addOpen} data-add-view-opener data-press-keeps-focus onClick={(event) => onAdd(event.currentTarget)}>
          <Plus size="small" />
        </button>
      ) : null}
      <button type="button" className={styles.viewTitleTool} aria-label={actionsLabel} aria-haspopup="dialog"
        aria-expanded={actionsOpen} data-view-title-actions onClick={(event) => onActions(event.currentTarget)}>
        <DotsHorizontal size="small" />
      </button>
    </div>
  );
}
