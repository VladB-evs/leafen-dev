/**
 * A page's "…" sheet asks the top bar to open the page's path as its sheet,
 * as the bar's own last piece opens it on a phone (TopBarBreadcrumbs): the
 * bar owns the path, its pieces and where each goes.
 */
const PAGE_PATH_SHEET_EVENT = "leafen:page-path-sheet";

export function requestPagePathSheet(pageId: string) {
  window.dispatchEvent(new CustomEvent<string>(PAGE_PATH_SHEET_EVENT, { detail: pageId }));
}

export function onPagePathSheetRequest(listener: (pageId: string) => void): () => void {
  const handle = (event: Event) => listener((event as CustomEvent<string>).detail);
  window.addEventListener(PAGE_PATH_SHEET_EVENT, handle);
  return () => window.removeEventListener(PAGE_PATH_SHEET_EVENT, handle);
}
