package app

import (
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A block a workspace move brings is made and last changed by the accounts
// its maker and last editor were paired with, as its page is
// (workspace_import_archive_page_maker.go): a Leafen file's block lines
// carry who made and last changed each block on the server it came from
// (createdBy, lastEditedBy) and, among them, the people its workspace keeps
// by name (keptCreatedBy, keptLastEditedBy; workspace_move_kept_people.go).
// Where one of them was not paired, the block is the importing person's and
// names them by their stand-in beside it (notion_imported_block_authors.go):
// its maker always, its last editor while it is as the move left it. Every
// block of a moved workspace read in its menu as made and last changed by the
// person who moved it, while its pages and rows named their own people
// (2026-12-02). A restore that is no move names no one: its blocks are the
// importing person's, as its pages are.

// archiveBlockPeople are who made and last changed a block on the Leafen
// server it was exported from, by that server's IDs, and those of them its
// workspace kept by name.
type archiveBlockPeople struct {
	CreatedBy    string `json:"createdBy,omitempty"`
	LastEditedBy string `json:"lastEditedBy,omitempty"`
	archiveKeptAuthors
}

// workspaceExportBlockPeoplePatch is the JSON a block line adds for who made
// and last changed the block aliased block, and those of them its workspace
// keeps by name (the last editor's while the block is as they left it); a
// field without one is left out.
func workspaceExportBlockPeoplePatch(block string) string {
	return `json_object('createdBy', NULLIF(` + block + `.[[created_by]], ''), 'lastEditedBy', NULLIF(` + block + `.[[last_edited_by]], ''),
			'keptCreatedBy', (SELECT NULLIF([[authors]].[[created_source]], '') FROM {{leafen_notion_imported_block_authors}} AS [[authors]]
				WHERE [[authors]].[[block_id]] = ` + block + `.[[id]]),
			'keptLastEditedBy', (SELECT CASE WHEN [[authors]].[[edited_at]] = ` + block + `.[[updated]] THEN NULLIF([[authors]].[[edited_source]], '') END
				FROM {{leafen_notion_imported_block_authors}} AS [[authors]] WHERE [[authors]].[[block_id]] = ` + block + `.[[id]]))`
}

// workspaceImportArchiveBlockAuthors is who made and last changed a page's or
// a database page's block here, by its imported ID, read for the pass that
// writes it last, its full one; none for a block whose line names no one the
// move brings.
func workspaceImportArchiveBlockAuthors(
	db workspaceImportArchiveQueryer, baseMode string, people archiveBlockPeople, importedID string,
) (map[string]workspaceImportArchiveAuthors, error) {
	if baseMode != "full" {
		return nil, nil
	}
	authors, err := workspaceImportArchiveKeptAuthorsOf(db, people.CreatedBy, people.LastEditedBy, people.archiveKeptAuthors)
	if err != nil || authors == (workspaceImportArchiveAuthors{}) {
		return nil, err
	}
	return map[string]workspaceImportArchiveAuthors{importedID: authors}, nil
}

// keepWorkspaceImportBlockAuthors gives restored blocks, once they keep their
// times, who made and last changed them: the accounts paired, or beside the
// importer the stand-ins of those not paired.
func keepWorkspaceImportBlockAuthors(app core.App, workspaceID string, authors map[string]workspaceImportArchiveAuthors) error {
	ids := make([]string, 0, len(authors))
	for id := range authors {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		people := authors[id]
		if people.CreatedBy != "" || people.EditedBy != "" {
			if _, err := app.DB().NewQuery(`UPDATE {{leafen_blocks}} SET
				[[created_by]] = CASE WHEN {:createdBy} != '' THEN {:createdBy} ELSE [[created_by]] END,
				[[last_edited_by]] = CASE WHEN {:editedBy} != '' THEN {:editedBy} ELSE [[last_edited_by]] END
				WHERE [[id]] = {:id} AND [[workspace_id]] = {:workspaceId}`).Bind(dbx.Params{
				"createdBy": people.CreatedBy, "editedBy": people.EditedBy, "id": id, "workspaceId": workspaceID,
			}).Execute(); err != nil {
				return err
			}
		}
		if err := keepImportedBlockAuthors(app, workspaceID, id, people.MadeBy, people.EditedStandIn, false); err != nil {
			return err
		}
	}
	return nil
}
