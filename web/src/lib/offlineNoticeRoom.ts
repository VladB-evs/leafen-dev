import { useEffect, useSyncExternalStore } from "react";
import "./offlineNoticeRoom.css";

/*
 * The room the connection notice (SyncStatusBadge) takes at the screen's
 * foot, kept clear by what a phone draws there: a window or a sheet keeps it
 * at its own foot and the page's round foot buttons stand over it
 * (offlineNoticeRoom.css). A phone's bar has no "오프라인" and its drawer's
 * cloud is under whatever covers the page, so over a whole-screen window —
 * settings, a page's export, a sheet — the notice is what says the
 * connection is lost, as Notion's phone says it in its export and share
 * windows themselves (seen 2026-12-03 on a Galaxy A90, Chrome 411, offline:
 * the export screen gives way to one line at the foot, the share sheet to
 * "오프라인 상태입니다"); it covers none of their buttons. The room is the
 * notice's height from its top to the screen's foot and 8px over it, kept up
 * to date as the notice's words wrap; it goes with the notice.
 */
const GAP = 8;

/** Keeps the room of the notice drawn as `notice` while it is drawn (null: none). */
export function useOfflineNoticeRoom(notice: HTMLElement | null) {
  useEffect(() => {
    if (!notice || typeof window === "undefined") return undefined;
    const root = document.documentElement;
    const measure = () => {
      const top = notice.getBoundingClientRect().top;
      root.style.setProperty("--offline-notice-room", `${Math.max(0, Math.ceil(window.innerHeight - top + GAP))}px`);
      root.setAttribute("data-offline-notice-room", "");
    };
    measure();
    const sizes = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(measure);
    sizes?.observe(notice);
    window.addEventListener("resize", measure);
    return () => {
      sizes?.disconnect();
      window.removeEventListener("resize", measure);
      root.removeAttribute("data-offline-notice-room");
      root.style.removeProperty("--offline-notice-room");
    };
  }, [notice]);
}

function subscribeModal(listener: () => void) {
  if (typeof MutationObserver === "undefined" || typeof document === "undefined") return () => {};
  const watch = new MutationObserver(listener);
  watch.observe(document.body, { attributes: true, attributeFilter: ["data-modal-open"] });
  return () => watch.disconnect();
}

/**
 * Whether a modal window covers the page now: the body is marked so while it
 * is open (modalFocus.ts). What the page draws under it — a phone's open
 * drawer with its cloud — shows nothing meanwhile.
 */
export function useModalOverPage() {
  return useSyncExternalStore(subscribeModal, () => document.body.hasAttribute("data-modal-open"), () => false);
}
