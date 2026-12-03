package app

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A Notion migration kept a row's last editor as of Notion's last edit, which
// Notion gives to the minute, while the row it made and last changed in one
// minute keeps a time within that minute, past its start, to keep the order
// of the minute's rows (notion_import_row_minutes.go). So such a row, left as
// the migration made it, read its last editor as the person who moved it, in
// its cell, a filter, the public API and the MCP tools. A migration now keeps
// the time the row keeps (stampNotionImportedAuthors); the records kept
// before take it too where the page or row still keeps the time the
// migration gave it: last changed when it was made, within the minute that
// starts at the kept time, its row's body the same — a change made here
// since keeps a time of its own.

// keepNotionImportedEditorsAtStoredTimes moves each such record's time to the
// one its page or row keeps.
func keepNotionImportedEditorsAtStoredTimes(app core.App) error {
	const kept = `CAST(ROUND((julianday([[page]].[[updated]]) - 2440587.5) * 86400000) AS INTEGER)`
	_, err := app.DB().NewQuery(`
		UPDATE {{leafen_notion_imported_authors}} SET [[edited_at]] = (
			SELECT ` + kept + ` FROM {{leafen_pages}} AS [[page]]
			WHERE [[page]].[[id]] = {{leafen_notion_imported_authors}}.[[page_id]])
		WHERE [[edited_source]] != '' AND [[edited_at]] > 0 AND [[edited_at]] % 60000 = 0
			AND EXISTS (SELECT 1 FROM {{leafen_pages}} AS [[page]]
				WHERE [[page]].[[id]] = {{leafen_notion_imported_authors}}.[[page_id]] AND [[page]].[[updated]] = [[page]].[[created]]
					AND ` + kept + ` > {{leafen_notion_imported_authors}}.[[edited_at]]
					AND ` + kept + ` < {{leafen_notion_imported_authors}}.[[edited_at]] + 60000
					AND NOT EXISTS (SELECT 1 FROM {{leafen_database_row_pages}} AS [[body]]
						WHERE [[body]].[[row_id]] = [[page]].[[id]] AND [[body]].[[updated]] != ` + kept + `))
	`).Execute()
	return err
}

// validateNotionImportedEditorsAtStoredTimes is its check: the tables it
// reads and writes are there.
func validateNotionImportedEditorsAtStoredTimes(app core.App) error {
	for _, table := range []string{"leafen_notion_imported_authors", "leafen_pages", "leafen_database_row_pages"} {
		if !app.HasTable(table) {
			return fmt.Errorf("kept Notion editors at their stored times: the table %s is missing", table)
		}
	}
	return nil
}
