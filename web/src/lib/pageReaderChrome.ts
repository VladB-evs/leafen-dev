import { useProductPagesSelect } from "@/components/product/productPagesStore";

/**
 * What a page's bar and "⋯" offer one who may only read it or comment on it,
 * one rule for a page (TopBar, RowMenuActions), a database row's page opened
 * whole and its peek (DatabaseRowPageActions, useDatabaseRowPageMenu), as
 * Notion's (a page seen 2026-10-08; a row's page and its peek seen
 * 2026-11-28 in Chrome at 1440, dpr 1, two tabs at different times, as a
 * guest given read and comment on the page above). Who opens the page's
 * updates is opensPageUpdates' own rule.
 */

/**
 * Whether the bar offers the page's share and its link: not to a guest who
 * may not edit the page, whose bar keeps its edited time, ☆ and "⋯" alone — a
 * page's, a row's page opened whole ("편집 시각 · ☆ · ⋯") and its peek ("☆ ·
 * ⋯"); a member reading it keeps them, and so does a guest who edits.
 */
export function barOffersShare(canEdit: boolean, guest: boolean): boolean {
  return canEdit || !guest;
}

/** Whether the reader is a guest of the workspace `workspaceId`. */
export function useWorkspaceGuest(workspaceId: string | undefined): boolean {
  return useProductPagesSelect((pages) => pages?.workspaces?.find(({ id }) => id === workspaceId)?.guest === true);
}

/**
 * The rows of a page's "⋯" one who may not edit it is offered, the others
 * left out rather than dimmed: "링크 복사", "페이지 내용 복사하기" (dimmed
 * for a guest), "편집 제안" to one who may comment, "알림 받기" and "더
 * 보기" with "프레젠테이션 모드" and "내보내기" (dimmed) — and no edited foot
 * under them (seen on a row's page, opened whole and in its peek, as on a
 * page: "링크 복사 · 페이지 내용 복사하기 · 알림 받기 · 더 보기" to a read
 * guest, "편집 제안" before "알림 받기" to a comment guest).
 */
const READER_ROWS = new Set(["link", "contents", "suggest", "notify", "more", "present", "export", "analytics"]);

export type PageMenuRowKey = "link" | "contents" | "send" | "duplicate" | "duplicate-private" | "move" | "merge-csv" | "history" | "analytics"
  | "theme" | "suggest" | "notify" | "lock" | "archive" | "trash" | "more" | "present" | "undo" | "import" | "export" | "read-log"
  | "connections" | "wiki";

/** Whether the page's "⋯" offers `row` to its reader: every row to one who may edit, the reader's rows alone otherwise. */
export function pageMenuOffers(row: PageMenuRowKey, canEdit: boolean): boolean {
  return canEdit || READER_ROWS.has(row);
}

/**
 * Whether one may archive or unarchive a page — a page, a database row's
 * page, a database, wherever "보관" or "보관 취소" is offered: the
 * workspace's own people, never a guest, whatever they may do on it; the
 * server refuses a guest's (page_metadata_guest.go). Notion's "보관" goes
 * with its plan: on the Business plan its owner's page "⋯" has it between
 * "페이지 잠금" and "휴지통으로 이동", on the free plan no one's does (seen
 * 2026-11-28 in Chrome at 1440, two tabs at different times each);
 * Leafen, which has no plans, offers it as the Business plan does, to the
 * workspace's people, in the same place. No guest's has it — a guest's row
 * page "⋯", opened whole or in its peek, given edit or full access (seen
 * 2026-11-28 in Chrome at 1054 wide, two tabs at different times).
 */
export function archivesPages(guest: boolean): boolean {
  return !guest;
}

/**
 * The rows a guest's page "⋯" leaves out — a page's and a database row's
 * page's, opened whole or in its peek, alike (seen 2026-11-16 on a page, and
 * 2026-11-28 on a row's page given edit, then full access, two tabs each):
 * "보관" (archivesPages), and Leafen's read log but with full access, which
 * it takes (read_log_routes.go). "더 보기 › 실행 취소" is a guest's given edit
 * as anyone's, while the page holds a step (pageHoldsUndo). "옮기기" is dimmed
 * without full access, a guest's or a member's, as the server's move asks it.
 * "더 보기 › 위키로 전환" and its undoing, and the sidebar row's, take full
 * access, a guest's or a member's — a page's (a row's page has none) — as
 * Notion's (seen 2026-11-28 in Chrome, two tabs at different times: a guest
 * given full access made the wiki and undid it; 2026-12-03: a member given
 * edit had it in neither menu, in two sidebar tabs and a page's "더 보기",
 * while one with full access had it in both) and the server's (wiki_guest.go).
 * No guest's menu copies the page into another workspace, a
 * workspace of their own included — no "페이지 복제 ›" in a page's "⋯", a
 * row's page's, the phone's sheet or a sidebar row's, and no other workspace
 * at the foot of their "옮기기" — as Notion's guest menus no longer offer it
 * (seen 2026-11-29 in Chrome, two tabs at different times each: a page's "⋯"
 * given edit or full access, a sidebar row's on the page topping what is shared
 * with them and on a page under one they edit); the page stays with the
 * workspace that shares it, as its contents and export do, and the server
 * refuses such a copy (page_duplication_guest.go). On a phone the "작업"
 * sheet's "연결 ›" is a guest's with full access alone — a page's, a
 * full-page database's and a row's page's — as Notion's Android app shows
 * it (seen 2026-12-02 on the Galaxy A90, each access twice in two app
 * starts: given full access the row was there, given edit, comment or read
 * it was not), where the desk's "더 보기 › 연결" is a guest's given edit too.
 */
export function pageMenuGuestRows(guest: boolean, fullAccess: boolean) {
  return { archive: archivesPages(guest), readLog: !guest || fullAccess, move: movesFromPage(fullAccess),
    contents: copiesPageContents(guest, fullAccess), wiki: fullAccess, copyElsewhere: !guest, phoneConnections: !guest || fullAccess };
}

/**
 * Whether one may move a page, or blocks out of it to another page — the
 * page's "⋯" and a block's or a database row's ⋮⋮ "옮기기" alike: only with
 * the page's full access, a guest's or a member's, which the server's page,
 * row and block moves ask (page_move_access.go). Notion's tip is the same for
 * each, "옮기기" dimmed for a guest given edit (seen 2026-11-29 in Chrome at
 * 1440, dpr 1, two tabs at different times: a page's "⋯", and the ⋮⋮ of a
 * line, a toggle, a synced block, a simple table, a sub-page, an inline
 * database and a database row). Within its own page a block still moves by
 * dragging, and copying and pasting is untouched.
 */
export function movesFromPage(fullAccess: boolean): boolean {
  return fullAccess;
}

/** Whether the page's "⋯" ends with when and by whom it was last edited: only for one who may edit it. */
export function pageMenuShowsEditedFoot(canEdit: boolean): boolean {
  return canEdit;
}

/**
 * Whether one who may only read or comment on a page is offered to ask for
 * edit access — in the share window's band alone ("나만 이 페이지를 볼 수
 * 있습니다." or "…댓글을 달 수 있습니다." and "편집 권한 요청"), never in
 * the bar nor its "⋯": Notion's bar stays "편집 시각 · 공유 · 링크 · ☆ · ⋯"
 * and its "⋯" has no such row (seen 2026-11-28 in Chrome at 1440, dpr 1: the
 * workspace's owner given read, and comment, on a page shared from its test
 * page, the band in the window each time; a member given read on another
 * member's private page, two tabs, no request in the bar). The workspace's own
 * members ask; a guest, a restricted member and a reader of an app's
 * workspace aren't offered it (seen 2026-11-07: no band in the window).
 */
export function shareAsksEdit({ guest, restricted, appManaged }: { guest: boolean; restricted: boolean; appManaged: boolean }): boolean {
  return !appManaged && !guest && !restricted;
}

/**
 * Whether "페이지 내용 복사하기" and "내보내기" are offered (not dimmed) to
 * whoever reads the page: to the workspace's own people whatever they may do
 * on it — a member given read or comment copies its Markdown and exports it —
 * and to a guest only with the page's full access, dimmed for one allowed to
 * edit, comment or read, as Notion's (seen 2026-11-28 in Chrome, two tabs at
 * different times each: the workspace's owner given read and comment had
 * both, the copy taking the body's Markdown; a guest given edit, comment or
 * read had them dimmed, one given full access had them on, a page's "⋯" and
 * a row's page's alike). The server exports a guest's page by the same rule
 * (workspace_export_guest.go).
 */
export function copiesPageContents(guest: boolean, fullAccess: boolean): boolean {
  return !guest || fullAccess;
}
