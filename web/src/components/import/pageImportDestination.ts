import { untitledPageDisplayTitle } from "@/lib/pageTitle";
import type { Page } from "@/types";
import type { ImportDestination } from "./ImportDialog";

/**
 * Where a page's own "⋯ › 더 보기 › 가져오기" or "CSV와 병합" imports to.
 * A full database's page, an inline database opened alone and a wiki's root
 * ask first (DatabaseImportQuestion), as Notion's do (seen 2026-12-01 in
 * Chrome, its owner and a guest given edit, two tabs at different times
 * each); any other page takes the files under it, with no question. Their
 * "CSV와 병합", and the question's "여기로 가져오기", merge into their
 * database — a wiki's into its own. An inline database's own menus have no
 * "가져오기", only "CSV와 병합" (useBlockPageMenu), as Notion's.
 */
export function pageImportDestination(page: Page, mode?: "csvMerge", inlineDatabaseOpen = false): ImportDestination {
  const wikiRoot = page.isWiki === true && page.wikiRootId === page.id;
  const destination: ImportDestination = { pageId: page.id, title: page.title || untitledPageDisplayTitle(page),
    ...(wikiRoot && page.wikiDataSourceId ? { mergeDataSourceId: page.wikiDataSourceId } : {}) };
  if (mode === "csvMerge") return { ...destination, format: "csv", mergeIntoPage: true };
  return page.kind === "database" || wikiRoot || inlineDatabaseOpen ? { ...destination, askFirst: true } : destination;
}
