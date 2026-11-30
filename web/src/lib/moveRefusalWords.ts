import { productRefusalReason } from "@/lib/productErrorPresentation";

/**
 * What a refused move or copy says, on every screen that sends something
 * somewhere — the move windows, "페이지 위치:", a row's "옮기기", the
 * sidebar's drops, a move to another workspace: why the server refused, as
 * its screens say a reason one can act on (a place one may only view or
 * comment on, a lock, another workspace, a database's page without full
 * access to it), or `failed`, the screen's own words, when it named none.
 */
export function moveRefusalWords(error: unknown, failed: string): string {
  return productRefusalReason(error, "contentGraph.update") || failed;
}
