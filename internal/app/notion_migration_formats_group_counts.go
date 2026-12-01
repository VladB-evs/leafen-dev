package app

// Whether a view's groups show their counts, which Notion's API doesn't give
// (seen 2026-11-30: a board's views API read was the same with its counts
// shown and hidden): the reader reads it in the person's Notion
// (notion_migration_formats_reader.js) — a board's one count for the view,
// which a person's new board shows and one made through the API doesn't,
// and another view's, which a person turns on (seen 2026-11-30).

// notionMigrationApplyGroupCounts shows or hides a view's group counts as
// Notion's: a board's all at once (boardGroupSettings.tsx), another view's
// where it groups its rows; a view the reading said nothing of keeps them.
func notionMigrationApplyGroupCounts(viewType string, counts *bool, config map[string]any) {
	if counts == nil {
		return
	}
	if viewType == graphViewTypeBoard {
		delete(config, "groupCountsHidden")
		delete(config, "hiddenGroupCounts")
		if !*counts {
			config["groupCountsHidden"] = true
		}
		return
	}
	delete(config, "showGroupCounts")
	if *counts {
		config["showGroupCounts"] = true
	}
}
