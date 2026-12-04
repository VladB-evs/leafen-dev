"use client";

import { useTranslation } from "react-i18next";
import { CheckIcon } from "@/icons/leafen";
import { usePageNames } from "@/lib/pageNames";
import type { Page } from "@/lib/types";
import type { AutomationTargets } from "./automationTargetDatabases";
import type { AutomationAddedPage } from "./automationStepResults";
import menuStyles from "./automationTargetMenu.module.css";
import styles from "./AutomationAddedPageChoices.module.css";

/**
 * An earlier step's mark: its place in a round of the words' color, the
 * number in the ground's, as Notion's (seen 2026-12-04 at dpr 1): 16px with
 * a 12px number in a list's 20px mark box, 12px with a 9px number and 4px
 * before the words on a chip.
 */
export function AutomationStepMark({ step, chip = false }: { step: number; chip?: boolean }) {
  return <span className={styles.mark} data-chip={chip || undefined} aria-hidden="true">{step}</span>;
}

/** A chip's words for the page an earlier step adds: "❶ 페이지 추가됨". */
export function AutomationAddedPageWords({ step }: { step: number }) {
  const { t } = useTranslation("databaseView");
  return <span className={styles.words}><AutomationStepMark step={step} chip />{t("messageNames.addedPage")}</span>;
}

/**
 * The pages earlier add steps make, listed under "이 자동화에서 검색" in a
 * step's open or edit list, as Notion's (seen 2026-12-03 and 2026-12-04):
 * "❶ 페이지 추가됨", "〈its database〉에" under it, those whose words a search
 * holds (a word they don't hold leaves none).
 */
export function AutomationAddedPageOptions({ pages, query, chosen, databaseTitle, check = false, onPick }: {
  pages: readonly AutomationAddedPage[];
  query: string;
  /** The add step chosen, if one is. */
  chosen?: string;
  databaseTitle(databaseId: string): string;
  /** Whether a chosen one shows a check, as the database list's "이 페이지" does. */
  check?: boolean;
  onPick(page: AutomationAddedPage): void;
}) {
  const { t } = useTranslation("databaseView");
  const words = t("messageNames.addedPage");
  const needle = query.trim().toLowerCase();
  if (needle && !words.toLowerCase().includes(needle)) return null;
  return <>{pages.map((page) => <button key={page.actionId} type="button" role="option" aria-selected={chosen === page.actionId}
    className={menuStyles.targetOption} data-automation-added-page={page.step} onClick={() => onPick(page)}>
    <span className={menuStyles.targetMark}><AutomationStepMark step={page.step} /></span>
    <span>
      <span className={menuStyles.targetTitle}>{words}</span>
      <span className={menuStyles.targetPath}>{t("addedPageInto", { database: databaseTitle(page.databaseId) })}</span>
    </span>
    {check && chosen === page.actionId ? <CheckIcon size="small" aria-hidden="true" /> : null}
  </button>)}</>;
}

/** Whether a list's "이 자동화에서 검색" holds an added page for these words. */
export function addedPagesShown(pages: readonly AutomationAddedPage[], query: string, words: string) {
  const needle = query.trim().toLowerCase();
  return pages.length > 0 && (!needle || words.toLowerCase().includes(needle));
}

/** A database's name, as the lists name it: one of the page's, or one read for an action that aims at it. */
export function useAutomationDatabaseTitle(databases: readonly Page[], targets: AutomationTargets) {
  const pageNames = usePageNames();
  return (id: string) => pageNames.title({ title: databases.find((database) => database.id === id)?.title ?? targets[id]?.title ?? "", kind: "database" });
}
