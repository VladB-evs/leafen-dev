import { useCallback, useState } from "react";
import { i18next } from "@/i18n";
import { knownTeamspaceName } from "@/lib/teamspaceNames";
import { pageReachNow, usePageReachAhead } from "@/lib/usePageOnlyReader";
import type { Session } from "@/types";
import { confirmAction } from "./ConfirmActionDialog";

type MovingPage = { id: string; teamspaceId?: string | null };

/**
 * The move window's question, as Notion's asks it (seen 2026-12-02 in its
 * Business trial, two tabs at two times: a private page shared with its
 * workspace, a teamspace chosen in "옮기기" — the window went at the press
 * as the question showed, and "취소" left the page where it was, the window
 * gone). `ask` hides the window from the press on (`asking`), so the press
 * answers on the next frame whatever the question waits for, and on a no
 * closes it. The question to a teamspace reads the moving page's own reach,
 * read as the window opens (usePageReachAhead), so a press there finds it
 * heard; one made sooner waits for that read with the window already gone,
 * and nothing moves before the question is right.
 */
export function useMoveQuestion(session: Session, page: MovingPage | undefined, close: () => void) {
  const [asking, setAsking] = useState(false);
  usePageReachAhead(session, page && !page.teamspaceId ? page.id : undefined);
  // A question that fails counts as a no: nothing moves, and the window hidden at the press closes.
  const ask = useCallback(async (question: Promise<boolean>) => {
    setAsking(true);
    const yes = await question.catch(() => false);
    if (!yes) close();
    return yes;
  }, [close]);
  return { asking, ask };
}

/**
 * Reads ahead what a move's question will read (confirmMoveUnder,
 * confirmPlaceMove), as a page is dragged over where it would go, so its
 * drop lands at once: the page it would go under, or the page's own reach
 * on its way to a teamspace's top.
 */
export function readMoveReachAhead(session: Session, page: MovingPage, toTeamspaceId: string | undefined, under?: MovingPage) {
  const read = under ? (page.teamspaceId && !under.teamspaceId ? under.id : "") : toTeamspaceId && !page.teamspaceId ? page.id : "";
  if (read) void pageReachNow(session, read);
}

/**
 * Notion's question before a page or a database's row leaves a teamspace for
 * the top of private pages or a private page under it, from "옮기기" or a drop
 * in the sidebar (seen 2026-11-13 for a teamspace page and row through
 * "옮기기", 2026-12-02 under a private page): only its mover reaches it after,
 * its action white on red. Moving to another teamspace asks nothing.
 */
export function confirmMovePrivate(title: string) {
  return confirmAction({
    message: i18next.t("moveToDialog:privateConfirm", { title }),
    detail: i18next.t("moveToDialog:privateConfirmDetail"),
    confirmLabel: i18next.t("moveToDialog:privateConfirmAction"),
    danger: "filled",
  });
}

/**
 * The question a move under a page asks, where it asks one, and whether to go
 * on: a teamspace's page put under a page only its mover opens is made private
 * as at the top of private pages (confirmMovePrivate), as Notion's "옮기기"
 * asks under one of its mover's private pages (seen 2026-12-02 in its
 * Business trial). Under a teamspace's page, or a page others reach, nothing
 * is asked.
 */
export async function confirmMoveUnder(session: Session, page: { teamspaceId?: string | null }, title: string,
  under: MovingPage | undefined): Promise<boolean> {
  if (!page.teamspaceId || !under || under.teamspaceId) return true;
  return await pageReachNow(session, under.id) === "private" ? confirmMovePrivate(title) : true;
}

/**
 * The question a move to the top of a place asks, where it asks one, and
 * whether to go on: a teamspace's page made private (confirmMovePrivate),
 * and a page of the private pages that reaches others — shared with people,
 * the workspace or the web — going to a teamspace's top, whose members' access
 * takes the place of its own sharing, as Notion's asks (seen 2026-12-02 in its
 * Business trial in two tabs at different times: a private page shared with
 * everyone in the workspace asked before going to a teamspace, one shared
 * with no one went without asking, and one put under a teamspace's page went
 * without asking). Its action white on red, as Notion's. The page's reach is
 * read as it is now (pageReachNow): a teamspace's page moved under a private
 * page and back goes without asking, as Notion's (seen 2026-12-02, two tabs
 * at two times). The question names the teamspace on every path, as Notion's
 * does: `teamspace` where the caller knows it, else the name the sidebar read
 * (a drop on its heading or among its pages).
 */
export async function confirmPlaceMove(session: Session, page: MovingPage, title: string,
  toTeamspaceId: string | undefined, teamspace = ""): Promise<boolean> {
  if (toTeamspaceId === undefined) return true;
  if (!toTeamspaceId) return page.teamspaceId ? confirmMovePrivate(title) : true;
  if (page.teamspaceId) return true;
  const reach = await pageReachNow(session, page.id);
  if (reach === "private") return true;
  const name = teamspace || knownTeamspaceName(toTeamspaceId) || i18next.t("moveToDialog:intoTeamspaceFallback");
  return confirmAction({
    message: i18next.t("moveToDialog:intoTeamspaceConfirm", { teamspace: name }),
    detail: i18next.t("moveToDialog:intoTeamspaceConfirmDetail", { teamspace: name }),
    confirmLabel: i18next.t("moveToDialog:intoTeamspaceConfirmAction"),
    danger: "filled",
  });
}
