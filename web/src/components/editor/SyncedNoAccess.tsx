import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { LeafenApiError, request } from "@/apiTransport";
import { EyeSlashIcon } from "@/icons/leafen";
import { accessRequestKind, accessRequestWords, requestPageAccess, type AccessRequestOutcome } from "@/lib/accessRequests";
import { isDefinitiveReadDenial } from "@/lib/readDenial";
import type { Session } from "@/types";
import styles from "./SyncedNoAccess.module.css";

/**
 * Whether the reader may not open the page a synced copy's original is on,
 * asked once its body couldn't show the original: the server's answer that
 * the page isn't theirs, not a read that failed (lib/readDenial.ts). Null
 * until known, and while the original shows.
 */
export function useSyncedOriginalDenied(session: Session, pageId: string, missing: boolean): boolean | null {
  const [denied, setDenied] = useState<{ pageId: string; denied: boolean } | null>(null);
  useEffect(() => {
    if (!missing) return undefined;
    const controller = new AbortController();
    request<unknown>(`/pages/${encodeURIComponent(pageId)}?accessOnly=1`, { signal: controller.signal }, session)
      .then(() => setDenied({ pageId, denied: false }))
      .catch((error) => { if (!controller.signal.aborted) setDenied({ pageId, denied: isDefinitiveReadDenial(error) }); });
    return () => controller.abort();
  }, [missing, pageId, session]);
  return missing && denied?.pageId === pageId ? denied.denied : null;
}

/**
 * A synced copy whose original is on a page the reader can't open, in the
 * copy's place, as Notion's (seen 2026-11-28 in Chrome, two tabs at
 * different times): a box ringed in a hairline, a crossed-out eye, its name
 * and a line under it, and a button asking for access — here to the
 * original's page, through the page access request (lib/accessRequests.ts).
 * The button says how it went in its own words, dimmed, with nothing under
 * it and no notice, as Notion's (seen 2026-11-28, pressed as a second test
 * account): "권한 요청 완료" once the request is kept —
 * Leafen keeps one asked again while it waits as the same request — and
 * "나중에 다시 시도하기" when the server asks to wait (Notion's to a request
 * repeated soon after). It dims at the press, before the server answers
 * (asking for access is the server's to decide); read again, the box asks
 * anew, as Notion's does. A request refused for another reason says why
 * under the button, the button free to press again.
 */
export function SyncedNoAccess({ session, pageId }: { session: Session; pageId: string }) {
  const { t } = useTranslation(["blockItem", "routeState"]);
  const [outcome, setOutcome] = useState<AccessRequestOutcome | "later" | "busy" | "">("");
  const done = outcome === "requested" || outcome === "later";
  const ask = () => {
    if (outcome === "busy" || done) return;
    setOutcome("busy");
    void requestPageAccess(session, pageId, "view", (error) => error instanceof LeafenApiError && error.status === 429 ? "later" : undefined)
      .then(setOutcome);
  };
  const label = outcome === "requested" ? t("blockItem:synced.accessRequested") : outcome === "later" ? t("blockItem:synced.accessRequestLater")
    : t("routeState:requestAccess");
  return (
    <div className={styles.box} contentEditable={false} data-synced-no-access="">
      <EyeSlashIcon size="wide" weight="regular" className={styles.icon} aria-hidden="true" />
      <div className={styles.words}>
        <div className={styles.title}>{t("blockItem:synced.noAccess")}</div>
        <div className={styles.body}>{t("blockItem:synced.noAccessBody")}</div>
      </div>
      <button type="button" className={styles.request} aria-disabled={outcome === "busy" || done ? true : undefined}
        data-synced-access-request={done ? outcome : ""} onClick={ask}>{label}</button>
      {outcome === "not-allowed" || outcome === "not-found" || outcome === "failed" || typeof outcome === "object" ? (
        <div className={styles.outcome} role="status" data-synced-access-request-outcome={accessRequestKind(outcome)}>
          {accessRequestWords(outcome, (kind) => t(`routeState:accessRequest_${kind}`))}
        </div>
      ) : null}
    </div>
  );
}
