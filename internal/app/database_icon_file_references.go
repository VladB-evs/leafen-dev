package app

import (
	"encoding/json"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The pictures uploaded for a database block's icons are the block's files
// (block_kept_file.go). Before, nothing referenced them, and the cleanup of
// files never attached deleted them a day after their upload. Page history
// keeps them with a trigger, as it keeps a callout's icon, and every database
// block already stored — on a page, in block trash and in page history — takes
// references to the files still there, which takes back their scheduled
// deletion. A file already deleted stays gone; the record of its upload stays.

// ensureDatabaseIconHistoryReferences makes page history keep a database
// block's uploaded icons.
func ensureDatabaseIconHistoryReferences(app core.App) error {
	_, err := app.DB().NewQuery(`
		CREATE TRIGGER IF NOT EXISTS {{leafen_page_history_database_icon_references_INSERT}}
		AFTER INSERT ON {{leafen_page_history_block_spans}}
		WHEN NEW.[[type]] = 'inline_database' AND json_valid(NEW.[[content]])
		BEGIN
			INSERT OR IGNORE INTO {{leafen_file_references}}
				([[workspace_id]],[[page_id]],[[owner_kind]],[[owner_id]],[[property_id]],[[file_id]])
			SELECT NEW.[[workspace_id]], NEW.[[page_id]], 'page_history', NEW.[[block_id]] || ':' || NEW.[[valid_from]], '',
				{{leafen_files}}.[[id]]
			FROM {{leafen_files}}
			WHERE {{leafen_files}}.[[id]] IN (
					CASE WHEN json_extract(NEW.[[content]], '$.databaseIconType') = 'image'
						THEN replace(json_extract(NEW.[[content]], '$.databaseIcon'), '/api/leafen/v1/files/', '') END,
					CASE WHEN json_extract(NEW.[[content]], '$.linkedIconType') = 'image'
						THEN replace(json_extract(NEW.[[content]], '$.linkedIcon'), '/api/leafen/v1/files/', '') END)
				AND {{leafen_files}}.[[workspace]] = NEW.[[workspace_id]]
				AND EXISTS (SELECT 1 FROM {{leafen_pages}} WHERE [[id]] = NEW.[[page_id]]);
		END
	`).Execute()
	return err
}

func validateDatabaseIconHistoryReferences(app core.App) error {
	triggers := 0
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM [[sqlite_master]] WHERE [[type]] = 'trigger'
		AND [[name]] = 'leafen_page_history_database_icon_references_INSERT'`).Row(&triggers); err != nil {
		return err
	}
	if triggers != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}

// storedDatabaseIconBlock is a database block kept somewhere, with the
// record its files are referenced for.
type storedDatabaseIconBlock struct {
	WorkspaceID string `db:"workspace_id"`
	PageID      string `db:"page_id"`
	OwnerID     string `db:"owner_id"`
	Content     string `db:"content"`
}

// keepDatabaseIconFiles references the uploaded icons of the database blocks
// stored before they were referenced.
func keepDatabaseIconFiles(app core.App) error {
	const naming = `([[content]] LIKE '%"databaseIcon"%' OR [[content]] LIKE '%"linkedIcon"%')`
	for _, kept := range []struct{ ownerKind, query string }{
		{productFileReferenceOwnerBlock, `SELECT [[workspace_id]], [[page_id]], [[id]] AS [[owner_id]], [[content]]
			FROM {{leafen_blocks}} WHERE [[type]] = {:type} AND ` + naming},
		{productFileReferenceOwnerPageHistory, `SELECT [[workspace_id]], [[page_id]],
				[[block_id]] || ':' || [[valid_from]] AS [[owner_id]], [[content]]
			FROM {{leafen_page_history_block_spans}} AS [[span]] WHERE [[type]] = {:type} AND ` + naming + `
				AND EXISTS (SELECT 1 FROM {{leafen_pages}} AS [[page]] WHERE [[page]].[[id]] = [[span]].[[page_id]])`},
		{productFileReferenceOwnerBlockTrash, `SELECT [[trash]].[[workspace_id]], [[trash]].[[page_id]],
				[[trash]].[[root_block_id]] AS [[owner_id]], json_extract([[block]].[[value]], '$.content') AS [[content]]
			FROM {{leafen_block_trash_tombstones}} AS [[trash]],
				json_each([[trash]].[[snapshot_json]], '$.blocks') AS [[block]]
			WHERE json_extract([[block]].[[value]], '$.type') = {:type}
				AND ([[block]].[[value]] LIKE '%"databaseIcon"%' OR [[block]].[[value]] LIKE '%"linkedIcon"%')`},
	} {
		blocks := []storedDatabaseIconBlock{}
		if err := app.DB().NewQuery(kept.query).Bind(dbx.Params{"type": graphBlockTypeInlineDatabase}).All(&blocks); err != nil {
			return err
		}
		for _, block := range blocks {
			if err := referenceDatabaseIconFiles(app, kept.ownerKind, block); err != nil {
				return err
			}
		}
	}
	return nil
}

func referenceDatabaseIconFiles(app core.App, ownerKind string, block storedDatabaseIconBlock) error {
	fileIDs, err := graphBlockKeptFileIDs(app, block.WorkspaceID,
		&graphBlock{Type: graphBlockTypeInlineDatabase, Content: json.RawMessage(block.Content)})
	if err != nil || len(fileIDs) == 0 {
		return err
	}
	files := make(graphFilesValue, len(fileIDs))
	for index, fileID := range fileIDs {
		files[index] = graphFileValueItem{FileID: fileID}
	}
	return insertProductFileReferences(app, block.WorkspaceID, block.PageID, ownerKind, block.OwnerID, "", files)
}
