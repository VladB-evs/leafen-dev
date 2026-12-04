import type { AutomationAction, EditPagesAutomationAction, OpenPageAutomationAction } from "@/lib/types";

/**
 * A later step uses what an earlier step of the same automation gives, as
 * Notion's (seen 2026-12-03 and 2026-12-04): "페이지, 양식 또는 URL 열기" and
 * "페이지 편집 위치" offer, under "이 자동화에서 검색", the page each earlier
 * "페이지 추가 위치" step adds — "❶ 페이지 추가됨", "〈its database〉에" under
 * it — in a page's button, a database's button and a database's automation,
 * and its formulas name that page (automationFormulaNames). The number is the
 * add step's place: moved to second, it reads "❷". A step names the add step
 * by its ID, so moving steps keeps what it names; while that step isn't
 * before it, it reads unset without a warning — an open keeping where it
 * opens, an edit its changes under "페이지 전체 ⌄ 편집 데이터 소스 선택 ⌄ 에서"
 * (seen 2026-12-04 in two tabs) — and it names the page again once the step
 * is back before it. Closing the
 * settings keeps what it names, as Notion's (seen 2026-12-04 in two tabs: an
 * edit so named the page again when its add step was moved back after a
 * reopen). Kept so, an edit is unfinished from the close on — the button's
 * red mark, a press opening its settings, red once they reopen as a saved
 * unset step is — while an open is not: the press runs and fails (the server
 * refuses the run as one that can't go on, interactive_automation_step_results.go),
 * reopened it reads unset in grey, and an add step moved back before it then
 * leaves it unset and red with nothing to open in (withDroppedOpensCleared).
 * Deleting the add step lets go of it: an open reads "페이지 선택" and keeps
 * where it opens, an edit starts over with no changes.
 */

/** An earlier add step whose page a later step may open, edit or name: its ID, its database and its place, from 1. */
export type AutomationAddedPage = { actionId: string; databaseId: string; step: number };

const emptyFilter = () => ({ conjunction: "and", filters: [], groups: [] });

/** The add step a step's target names, if it names one. */
export function addedPageStepOf(target: unknown): string | null {
  if (!target || typeof target !== "object") return null;
  const { type, actionId } = target as { type?: unknown; actionId?: unknown };
  return type === "added_page" && typeof actionId === "string" ? actionId : null;
}

/** The add steps before the one at index that add to a database, each by its place. */
export function earlierAddedPages(actions: readonly AutomationAction[], index: number): AutomationAddedPage[] {
  return actions.slice(0, index).flatMap((action, at) => action.type === "add_page" && action.databaseId
    ? [{ actionId: action.id, databaseId: action.databaseId, step: at + 1 }] : []);
}

/** Whether the open or edit at index names an add step that isn't before it. */
export function addedPageStepDropped(actions: readonly AutomationAction[], index: number) {
  const action = actions[index];
  const step = action?.type === "open_page" || action?.type === "edit_pages" ? addedPageStepOf(action.target) : null;
  return step !== null && !earlierAddedPages(actions, index).some((page) => page.actionId === step);
}

/** The opens and edits among the actions that name an add step not before them, by ID: an editor's as it opens. */
export function droppedSteps(actions: readonly AutomationAction[]) {
  return new Set(actions.flatMap((action, index) => addedPageStepDropped(actions, index) ? [action.id] : []));
}

/**
 * The actions after a move, an open that named an add step not before it as
 * the editor opened (dropped, droppedSteps) left unset with nothing to open
 * in once that step comes back before it, as Notion's (seen 2026-12-04 in two
 * tabs: "⚠ 페이지 선택 ⌄ 열기", its "에서" chip gone, the button red). Left
 * so, it is let go of in dropped: what is picked for it after is kept.
 */
export function withDroppedOpensCleared(actions: AutomationAction[], dropped: Set<string>): AutomationAction[] {
  return actions.map((action, index) => {
    if (action.type !== "open_page" || !dropped.has(action.id) || addedPageStepOf(action.target) === null || addedPageStepDropped(actions, index)) return action;
    dropped.delete(action.id);
    return { ...action, pageId: "", target: undefined, openIn: undefined };
  });
}

/**
 * The actions as they read: an open naming an add step that isn't before it
 * reads unset, with no page, and an edit's database is its add step's — one
 * whose add step isn't before it keeps its own, its changes being of that
 * database, and its card reads unset (AutomationActionCardHead). The same
 * list when nothing changes.
 */
export function automationStepsResolved<A extends readonly AutomationAction[]>(actions: A): A {
  let changed = false;
  const resolved = actions.map((action, index) => {
    const step = action.type === "open_page" || action.type === "edit_pages" ? addedPageStepOf(action.target) : null;
    if (step === null) return action;
    const page = earlierAddedPages(actions, index).find((candidate) => candidate.actionId === step);
    let next: AutomationAction = action;
    if (action.type === "open_page" && !page) next = { ...action, pageId: "", target: undefined };
    if (action.type === "edit_pages" && page && page.databaseId !== action.target.databaseId) {
      next = { ...action, target: { ...action.target, databaseId: page.databaseId } };
    }
    changed ||= next !== action;
    return next;
  });
  return (changed ? resolved : actions) as A;
}

/**
 * The actions without one, any step naming its page letting go of it, as
 * Notion's (seen 2026-12-04) — unfinished just now, so taken out of saved,
 * the steps an editor warns on, as Notion's let go of read grey until saved.
 */
export function withoutAutomationStep(actions: readonly AutomationAction[], removedId: string, saved?: Set<string>): AutomationAction[] {
  return actions.filter((action) => action.id !== removedId).map((action) => {
    if ((action.type !== "open_page" && action.type !== "edit_pages") || addedPageStepOf(action.target) !== removedId) return action;
    saved?.delete(action.id);
    if (action.type === "open_page") return { ...action, pageId: "", target: undefined };
    return { ...action, changes: [], target: { type: "database", databaseId: "", filter: emptyFilter(), timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone } };
  });
}

/** An open aimed at the page an earlier step adds. */
export function openAddedPage(id: string, page: AutomationAddedPage): OpenPageAutomationAction {
  return { id, type: "open_page", pageId: "", target: { type: "added_page", actionId: page.actionId } };
}

/** An edit aimed at the page an earlier step adds, in its database: a new aim starts over, as another's does. */
export function editAddedPage(action: EditPagesAutomationAction, page: AutomationAddedPage): EditPagesAutomationAction {
  if (addedPageStepOf(action.target) === page.actionId) return action;
  return { ...action, target: { type: "added_page", actionId: page.actionId, databaseId: page.databaseId, filter: {} }, changes: [] };
}

/**
 * An edit's choices of an earlier step's page, "❶ 페이지 추가됨 ⌄ 편집", as
 * Notion's (seen 2026-12-03 and 2026-12-04): the pages the steps before it
 * add, the one it names, and what a pick of one makes of it.
 */
export function editStepChoices(actions: readonly AutomationAction[], index: number, action: EditPagesAutomationAction,
  onChange: (next: EditPagesAutomationAction) => void) {
  const pages = earlierAddedPages(actions, index);
  return { pages, chosen: chosenAddedPage(action, pages), onPick: (page: AutomationAddedPage) => onChange(editAddedPage(action, page)) };
}

/** The add step a step names, among those before it. */
export function chosenAddedPage(action: AutomationAction, earlier: readonly AutomationAddedPage[]) {
  const step = action.type === "open_page" || action.type === "edit_pages" ? addedPageStepOf(action.target) : null;
  return step === null ? undefined : earlier.find((page) => page.actionId === step);
}
