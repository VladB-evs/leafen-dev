package app

import "strings"

// Who made and last changed a page or a database page, as its "Created by"
// and "Last edited by" read: a Notion person a migration kept, or a person a
// workspace move kept as a stand-in, where the page's record keeps the
// person who brought them in (notion_imported_authors.go) — its last editor
// only while the page is as they left it — else the page's own. The cells,
// and the filters, sorts, formulas and rollups a query works out, an agent's
// rows, an export, a database page as the API and its permissions read it
// (and any page as the public API reads it, notion_public_kept_authors.go),
// workspace search's "Created by" and its results, the documents list and
// analytics read by this one rule (2026-12-02: a filter "Created by is" the
// kept maker found none of their rows, prop("Created by") named the person
// who moved them, and search found their pages under that person). A
// database page's reads its row as [[row]], its body as [[page]] and its
// page's record as [[row_record]]; keptCreatedBySQL and keptLastEditedBySQL
// read the same for any page.

const databaseRowKeptCreatedBySQL = `COALESCE((SELECT NULLIF([[imported]].[[created_source]], '') FROM {{leafen_notion_imported_authors}} [[imported]]
						WHERE [[imported]].[[page_id]] = [[row]].[[id]]), [[row_record]].[[created_by]], '')`

const databaseRowKeptLastEditedBySQL = `COALESCE((SELECT NULLIF([[imported]].[[edited_source]], '') FROM {{leafen_notion_imported_authors}} [[imported]]
						WHERE [[imported]].[[page_id]] = [[row]].[[id]] AND [[imported]].[[edited_at]] = COALESCE([[page]].[[updated]], [[row]].[[updated]])),
						[[row_record]].[[last_edited_by]], '')`

// keptCreatedBySQL is the maker of the page whose ID is pageID and whose
// record is aliased record.
func keptCreatedBySQL(pageID, record string) string {
	return strings.NewReplacer("[[row]].[[id]]", pageID, "[[row_record]]", record).Replace(databaseRowKeptCreatedBySQL)
}

// keptLastEditedBySQL is its last editor: the kept one while the page was
// last changed (updated, in milliseconds) when the move left it.
func keptLastEditedBySQL(pageID, updated, record string) string {
	return strings.NewReplacer("COALESCE([[page]].[[updated]], [[row]].[[updated]])", updated,
		"[[row]].[[id]]", pageID, "[[row_record]]", record).Replace(databaseRowKeptLastEditedBySQL)
}

// keptPageUpdatedSQL is when an ordinary page aliased page was last changed,
// in milliseconds, as a kept last editor's time is kept.
func keptPageUpdatedSQL(page string) string {
	return `CAST(ROUND((julianday(` + page + `.[[updated]]) - 2440587.5) * 86400000) AS INTEGER)`
}
