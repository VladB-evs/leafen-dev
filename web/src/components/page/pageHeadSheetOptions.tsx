import { useSyncExternalStore } from "react";
import { useTranslation } from "react-i18next";
import { CommentAddIcon, FolderIcon, InfoIcon, PhotoIcon, SmileyIcon, VerifiedIcon } from "@/icons/leafen";
import { PhoneSheetRow } from "../shell/PhoneSheet";
import { usePhoneVerifyOffer } from "./PagePhoneVerifySheet";

/** What a head's option row would offer, which a phone's "…" sheet offers in its place. */
export type PageHeadSheetOffer = {
  /** "아이콘 추가", while the page has no icon. */
  icon?: boolean;
  /** "커버 추가", or "커버 변경하기" while it has one. */
  cover?: "add" | "change";
  /** A database's description, by the words its head's control says it with. */
  description?: string;
  /** "댓글 추가". */
  comment?: boolean;
  /** "이동 경로 보기", which opens the top bar's path sheet (TopBarPathSheet). */
  path?: boolean;
  open(kind: "icon" | "cover" | "description" | "comment" | "path"): void;
};

const offers = new Map<string, PageHeadSheetOffer>();
const listeners = new Set<() => void>();
const changed = () => { for (const listener of listeners) listener(); };
const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => { listeners.delete(listener); };
};

/** The head of page `pageId` offers these in its sheet until the returned call takes them back. */
export function offerPageHeadSheet(pageId: string, offer: PageHeadSheetOffer) {
  offers.set(pageId, offer);
  changed();
  return () => {
    if (offers.get(pageId) !== offer) return;
    offers.delete(pageId);
    changed();
  };
}

/** What the head of page `pageId` offers its sheet now, if it offers anything. */
export function usePageHeadSheetOffer(pageId: string | undefined) {
  const offer = useSyncExternalStore(subscribe, () => pageId ? offers.get(pageId) : undefined, () => undefined);
  return offer && (offer.icon || offer.cover || offer.description || offer.comment || offer.path) ? offer : undefined;
}

/**
 * The head's options as rows of a page's "…" sheet, where Notion's Android
 * app puts them (seen 2026-12-02 on the Galaxy A90, an editing guest's page,
 * full-page database and database page, a comment-only guest's page;
 * 2026-12-03, a member's page and full-page database):
 * "아이콘 추가", "커버 추가" ("커버 변경하기" once it has one), a database's
 * "설명 추가", "댓글 추가", "이동 경로 보기", in the group after "휴지통으로
 * 이동", before its customizing rows. Each closes the sheet and starts on the
 * page; "이동 경로 보기" opens the path's sheet, as the app's does (seen
 * 2026-12-02 on the A90 three times: an editing guest's page and database
 * page, a read-only guest's page, whose sheet has that row alone). After it,
 * for the workspace's people, "인증 추가 ›" ("인증됨" at its end once
 * verified), whose sheet opens over this one (usePhoneVerifySheet).
 */
export function PageHeadSheetRows({ pageId, offer, onClose }: { pageId?: string; offer: PageHeadSheetOffer; onClose(): void }) {
  const { t } = useTranslation("pageHeader");
  const verify = usePhoneVerifyOffer(pageId);
  const press = (kind: Parameters<PageHeadSheetOffer["open"]>[0]) => () => {
    onClose();
    offer.open(kind);
  };
  return (
    <>
      {offer.icon ? <PhoneSheetRow more={false} icon={<SmileyIcon size="regular" />} label={t("addIcon")} onPress={press("icon")}
        data={{ "data-page-head-sheet": "icon" }} /> : null}
      {offer.cover ? <PhoneSheetRow more={false} icon={<PhotoIcon size="regular" />} label={t(offer.cover === "add" ? "addCover" : "changeCover")}
        onPress={press("cover")} data={{ "data-page-head-sheet": "cover" }} /> : null}
      {offer.description ? <PhoneSheetRow more={false} icon={<InfoIcon size="regular" />} label={offer.description} onPress={press("description")}
        data={{ "data-page-head-sheet": "description" }} /> : null}
      {offer.comment ? <PhoneSheetRow more={false} icon={<CommentAddIcon size="regular" />} label={t("addComment")} onPress={press("comment")}
        data={{ "data-page-head-sheet": "comment" }} /> : null}
      {offer.path ? <PhoneSheetRow more={false} icon={<FolderIcon size="regular" />} label={t("showPath")} onPress={press("path")}
        data={{ "data-page-head-sheet": "path" }} /> : null}
      {verify ? <PhoneSheetRow icon={<VerifiedIcon size="regular" />} label={t("addVerification")} value={verify.verified ? t("verify.verified") : undefined}
        onPress={verify.open} data={{ "data-page-head-sheet": "verify" }} /> : null}
    </>
  );
}
