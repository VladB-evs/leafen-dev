import { useState } from "react";
import { useTranslation } from "react-i18next";
import { X } from "@/icons/leafen";
import { personValue, storePersonValue } from "@/lib/browserStorage";
import { useWorkspaceGuest } from "@/lib/pageReaderChrome";
import type { Session } from "@/types";
import { useSidebarLayout } from "../shell/AppShell";
import { useWorkspaceMembershipAsk } from "../sidebar/WorkspaceMembershipRequest";
import styles from "./PageGuestBand.module.css";

const AWAY = "page-guest-band-away";

/**
 * A guest's band at the head of a page on a phone, as Notion's Android app
 * shows a guest (seen 2026-12-02 on the Galaxy A90 at 411, twice): first in
 * what the page scrolls, so it goes up with the page, where the workspace
 * takes the guest's request to become a member. Its words say the reader is
 * a guest, its button opens the window that asks (the sidebar's "새로" opens
 * the same), and its "×" puts it away in that workspace for the person on
 * this browser. Notion's desktop shows a guest no such band (seen in Chrome
 * at 1440 in two tabs), so a wider screen has none either.
 */
export function PageGuestBand({ session, workspaceId }: { session: Session; workspaceId: string }) {
  const { t } = useTranslation(["sidebar", "common"]);
  const { phone } = useSidebarLayout(true);
  const guest = useWorkspaceGuest(workspaceId);
  const place = { userId: session.user.id, part: workspaceId };
  const [, setPutAway] = useState(0);
  const away = personValue(AWAY, place) === "1";
  const ask = useWorkspaceMembershipAsk(session, phone && guest && !away ? workspaceId : null);
  if (!ask.asks) return ask.dialog;
  return (
    <>
      <div className={styles.band} data-page-guest-band>
        <p className={styles.words}>{t("membershipAskBand")}</p>
        <button type="button" className={styles.ask} aria-haspopup="dialog" onClick={ask.open}>
          {t("membershipAskSend")}
        </button>
        <button type="button" className={styles.close} aria-label={t("common:actions.close")}
          onClick={() => { storePersonValue(AWAY, "1", place); setPutAway((count) => count + 1); }}>
          <X size="micro" aria-hidden="true" />
        </button>
      </div>
      {ask.dialog}
    </>
  );
}
