package app

import (
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A sub-page's block taking the place of an earlier child_page block standing
// for the same page (fillChildPageBlocks) keeps that block's record: when it
// was made and last changed, and by whom, a person kept by name too. The block is the same page's in the
// same place; only its ID follows the page's. A restore brings a sub-page's
// block under an ID of its own, which the filling gave the page's at the time
// it ran: a block's menu read every restored sub-page's block as made then, by
// the person restoring (2026-12-02).

// childPageBlockRecord is what a block's record keeps of its making and its
// last change, with the people kept by name beside it
// (notion_imported_block_authors.go); a zero one keeps nothing.
type childPageBlockRecord struct {
	Created      int64  `db:"created"`
	Updated      int64  `db:"updated"`
	CreatedBy    string `db:"created_by"`
	LastEditedBy string `db:"last_edited_by"`
	WorkspaceID  string `db:"workspace_id"`
	KeptCreated  string `db:"kept_created"`
	KeptEdited   string `db:"kept_edited"`
}

// loadChildPageBlockRecord reads a block's record on a page; a zero one for a
// block without one.
func loadChildPageBlockRecord(app core.App, pageID, blockID string) (childPageBlockRecord, error) {
	record := childPageBlockRecord{}
	err := app.DB().NewQuery(`
		SELECT COALESCE([[block]].[[created]], 0) AS [[created]], COALESCE([[block]].[[updated]], 0) AS [[updated]],
			COALESCE([[block]].[[created_by]], '') AS [[created_by]], COALESCE([[block]].[[last_edited_by]], '') AS [[last_edited_by]],
			[[block]].[[workspace_id]], COALESCE([[authors]].[[created_source]], '') AS [[kept_created]],
			CASE WHEN ` + importedBlockEditStandsSQL + ` THEN [[authors]].[[edited_source]] ELSE '' END AS [[kept_edited]]
		FROM {{leafen_blocks}} AS [[block]]
		LEFT JOIN {{leafen_notion_imported_block_authors}} AS [[authors]] ON [[authors]].[[block_id]] = [[block]].[[id]]
		WHERE [[block]].[[id]] = {:id} AND [[block]].[[page_id]] = {:pageId}
	`).Bind(dbx.Params{"id": blockID, "pageId": pageID}).One(&record)
	if errors.Is(err, sql.ErrNoRows) {
		return childPageBlockRecord{}, nil
	}
	return record, err
}

// keepChildPageBlockRecords gives the sub-pages' blocks on a page, by their
// pages' IDs, the records of the blocks they took the places of.
func keepChildPageBlockRecords(app core.App, pageID string, kept map[string]childPageBlockRecord) error {
	for blockID, record := range kept {
		if record.Created <= 0 {
			continue
		}
		if _, err := app.DB().NewQuery(`
			UPDATE {{leafen_blocks}} SET [[created]] = {:created}, [[updated]] = {:updated},
				[[created_by]] = CASE WHEN {:createdBy} != '' THEN {:createdBy} ELSE [[created_by]] END,
				[[last_edited_by]] = CASE WHEN {:lastEditedBy} != '' THEN {:lastEditedBy} ELSE [[last_edited_by]] END
			WHERE [[id]] = {:id} AND [[page_id]] = {:pageId} AND [[type]] = {:type}
		`).Bind(dbx.Params{
			"id": blockID, "pageId": pageID, "type": graphBlockTypeChildPage, "created": record.Created,
			"updated": max(record.Updated, record.Created), "createdBy": record.CreatedBy, "lastEditedBy": record.LastEditedBy,
		}).Execute(); err != nil {
			return err
		}
		if record.KeptCreated != "" || record.KeptEdited != "" {
			if err := keepImportedBlockAuthors(app, record.WorkspaceID, blockID, record.KeptCreated, record.KeptEdited, false); err != nil {
				return err
			}
		}
	}
	return nil
}
