package app

// A migration from a bundle source moves from what its source names: the
// tool by its label, as every move's words name it (bundle_source_words.go),
// and the tool's own ID, which tells a screen whether it is another tool's
// bundle or a Leafen file brought into a workspace with pages, whose words
// say how to bring it in again (2026-12-02: a Leafen file's move said to
// send it again from the app and to open the tool's card).
type storedNotionMigrationSource struct {
	// SourceLabel names the tool a bundle source's migration moves from.
	SourceLabel string `db:"source_label"`
	// SourceTool is the tool's ID, as its bundle source keeps it.
	SourceTool string `db:"source_tool"`
}

// notionMigrationSourceToolSQL selects SourceTool for a migration row.
const notionMigrationSourceToolSQL = `COALESCE((SELECT [[bundle]].[[tool]] FROM {{leafen_bundle_import_sources}} AS [[bundle]]
				WHERE [[bundle]].[[connection_id]] = {{leafen_notion_migrations}}.[[connection_id]]), '') AS [[source_tool]]`
