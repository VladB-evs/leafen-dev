package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A page under a database item goes to the trash with the item and comes
// back with it (page_trash_state.go), while its own record stays as it was.
// The page list holds such a page but not the item, so a screen following
// the list heard nothing when someone else, another tab or an agent sent the
// item to the trash or brought it back, and a page under the item left open
// there kept its banner as it was until it was opened again, where a page
// under an ordinary page follows its page within a second or so (2026-11-30).
// As an item's trash event comes or goes, the pages right under its rows are
// changes of the list (notePageListChange): screens following it read them,
// and read again the paths above the pages they show that pass through them
// (usePagePathsAbove.ts), so the banner follows at the same moment. The pages
// under those follow through them, as under any page.

// noteRowTrashSubPagesChanged notes the pages right under the rows of the
// trash event named by its root row as changes of the page list.
func noteRowTrashSubPagesChanged(app core.App, rootRowID string) error {
	pageIDs := []string{}
	if err := app.DB().NewQuery(`
		SELECT [[page]].[[id]] FROM {{leafen_database_row_trash}} AS [[trash]]
		INDEXED BY [[idx_leafen_database_row_trash_root]]
		CROSS JOIN {{leafen_pages}} AS [[page]] ON [[page]].[[parent_id]] = [[trash]].[[row_id]]
			AND [[page]].[[data_source_id]] = ''
		WHERE [[trash]].[[root_row_id]] = {:rootId}
		ORDER BY [[page]].[[id]]
	`).Bind(dbx.Params{"rootId": rootRowID}).Column(&pageIDs); err != nil {
		return err
	}
	for _, pageID := range pageIDs {
		if err := notePageListChange(app, pageID); err != nil {
			return err
		}
	}
	return nil
}
