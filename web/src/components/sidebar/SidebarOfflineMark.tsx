import { useTranslation } from "react-i18next";

import { CloudOffIcon } from "@/icons/leafen";
import { useOfflineMarkHost, useOfflinePill } from "@/lib/offlinePill";
import { useModalOverPage } from "@/lib/offlineNoticeRoom";
import { useSidebarLayout } from "@/components/shell/AppShell";

import { styles } from "./sidebarStyles";

/**
 * Notion's struck-out cloud after the workspace's name while the connection
 * is lost, at the sidebar's foot and in a phone's drawer alike (seen
 * 2026-11-14), beside the top bar's "오프라인" (offlinePill.ts). Notion's
 * opens a small card saying so when pressed; here, inside the switcher's
 * button, the same words are its tip. While a phone's drawer is open it is
 * what says so: the notice at the window's foot steps aside, as it covered
 * the drawer's foot. Under a window opened from it (settings, members) the
 * drawer stays open but says nothing, and the notice stands over the window
 * (2026-12-03 on a phone: settings over the drawer showed neither).
 */
export function SidebarOfflineMark() {
  const { t } = useTranslation("syncStatusBadge");
  const { phone, sidebarOpen } = useSidebarLayout(true);
  const covered = useModalOverPage();
  useOfflineMarkHost(phone && sidebarOpen && !covered);
  const pill = useOfflinePill();
  if (!pill) return null;
  // At an address that no longer reaches Leafen, no reconnecting here: the band at the top takes the new one.
  const body = pill.addressGone ? t(pill.readOnly ? "addressGoneReadOnly" : "addressGone") : t("offlineMark.body");
  return (
    <span className={styles.wsOffline} role="img" aria-label={t("offlineMark.title")} data-sidebar-offline
      data-icon-tip={`**${t("offlineMark.title")}**\n${body}`} data-tip-wrap>
      <CloudOffIcon size="regular" aria-hidden="true" />
    </span>
  );
}
