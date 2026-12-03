import { useConnectionKnownLost } from "@/lib/offlinePill";

/**
 * The rows of a page's "⋯" that wait for the server: true dims a row, so it
 * does nothing pressed, and leaves out "연결 ›".
 */
export type PageMenuWaiting = {
  duplicate?: boolean; export?: boolean; wiki?: boolean; updates?: boolean; history?: boolean; readLog?: boolean; connections?: boolean;
};

const WAITING: PageMenuWaiting = { duplicate: true, export: true, wiki: true, updates: true, history: true, readLog: true, connections: true };
const NONE: PageMenuWaiting = {};

/**
 * Which rows of a page's "⋯" wait for the server while the connection is
 * known lost — as the foot notice says it, once Leafen's quiet seconds have
 * passed (offlinePill.ts) — and none the moment it is back: duplicating, the
 * export, turning into a wiki or back, the page's updates, its history and
 * Leafen's read log, which the server keeps as it does the history, dimmed,
 * and "연결 ›" left out, as Notion's phone "작업" sheet (seen 2026-12-03 on
 * a Galaxy A90's Chrome at 411, offline emulated, three times in one tab and
 * in its wider touch window: "복제", "번역", "내보내기", "위키로 전환",
 * "페이지 업데이트" and "버전 기록" at 0.4, "연결" gone, a dimmed row
 * pressed doing nothing; the favourite, share, link, contents copy, move,
 * trash, customizing, lock and notifications as they were, all back once
 * the connection is). Notion says no reason beside them.
 */
export function usePageMenuWaiting(): PageMenuWaiting {
  return useConnectionKnownLost() ? WAITING : NONE;
}
