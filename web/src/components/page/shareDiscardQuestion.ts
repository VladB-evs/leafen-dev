import type { TFunction } from "i18next";
import { confirmAction } from "@/components/ConfirmActionDialog";

/**
 * The question before an invite not yet sent goes, as Notion's share window
 * asks it (seen 2026-12-03 in Chrome at 1440, in two tabs at two times, the
 * screen read after each press): a chosen address's chip alone or with a
 * message, closed by Escape or by a press outside alike, asks, its "예"
 * solid red under light words over a plain "취소", 324 wide. True when the
 * invite is to go. The phone's invite screen asks it the same way.
 */
export function askDiscardInvite(t: TFunction): Promise<boolean> {
  return confirmAction({
    message: t("topBar:discardInviteTitle"), confirmLabel: t("topBar:discardInvite"), cancelLabel: t("topBar:keepInvite"),
    danger: "filled",
  });
}
