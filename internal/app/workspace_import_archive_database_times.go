package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A restored database and its data sources keep when they were made and last
// changed, as its pages and database pages do
// (workspace_import_archive_row_stamps.go): a Leafen archive's dataSource and
// databaseContainer lines carry createdAt and updatedAt (milliseconds), and
// the import gives them to the data source once it is written and to the
// database once its block is, on a page, in a database page's body or in the
// trash. Leafen's Notion API reads a database's created_time and
// last_edited_time from its record and a data source's from its own, so every
// database and data source of a file restored, into a new workspace or the
// one a file going into a workspace with pages is staged in, read as made and
// last changed when it was restored (2026-12-02). Where Leafen places a
// database on its page, it takes its block's last change as its own
// (refreshDatabaseContainerPlacements): the block keeps the database's times
// too, so a later write on the page leaves them. A line another tool writes
// without them, or with a time to come, keeps the restore's.
//
// A page's block, and a database page's, keeps its times so too: its block
// line carries them, and the block takes them once its last pass writes it. A block's menu and Leafen's
// Notion API read a block's from its record, so every line of a file restored
// read as made and last changed when it was restored, and a file going into a
// workspace with pages moved every line as made then (2026-12-02).

// workspaceImportArchiveTimes are when a restored database or data source was
// made and last changed, in milliseconds.
type workspaceImportArchiveTimes struct {
	CreatedAt int64 `json:"createdAt"`
	UpdatedAt int64 `json:"updatedAt"`
}

// workspaceImportArchiveTimesOf are the times a line carried, as they were,
// or none: a line without a made time, or with a time to come, carries none,
// and one without a last change was last changed when it was made.
func workspaceImportArchiveTimesOf(created, updated int64) *workspaceImportArchiveTimes {
	latest := time.Now().Add(time.Minute).UnixMilli()
	if created < 1 || created > latest || updated > latest {
		return nil
	}
	if updated < 1 {
		updated = created
	}
	return &workspaceImportArchiveTimes{CreatedAt: created, UpdatedAt: updated}
}

// withWorkspaceImportArchiveDatabaseTimes adds to times, by its imported ID,
// what the archive's databaseContainer line carries for the database whose
// block is sourceBlockID: nothing for one it holds no line of, or one whose
// line carries no times.
func withWorkspaceImportArchiveDatabaseTimes(
	db workspaceImportArchiveQueryer, times map[string]workspaceImportArchiveTimes, sourceBlockID, importedID string,
) (map[string]workspaceImportArchiveTimes, error) {
	var encoded string
	err := db.QueryRow(`SELECT value_json FROM entities WHERE kind = ? AND source_id = ?`,
		workspaceExportItemDatabaseContainer, sourceBlockID).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return times, nil
	}
	if err != nil {
		return nil, workspaceImportStorageError(err)
	}
	value := archiveDatabaseContainerValue{}
	if json.Unmarshal([]byte(encoded), &value) != nil {
		return nil, workspaceImportInputError()
	}
	kept := workspaceImportArchiveTimesOf(value.CreatedAt, value.UpdatedAt)
	if kept == nil {
		return times, nil
	}
	if times == nil {
		times = map[string]workspaceImportArchiveTimes{}
	}
	times[importedID] = *kept
	return times, nil
}

// workspaceImportArchiveBlockDatabaseTimes are the times of the database a
// page's or a database page's block places, read for the pass that writes it
// last, its full one; another block, or another pass, has none.
func workspaceImportArchiveBlockDatabaseTimes(
	db workspaceImportArchiveQueryer, baseMode, blockType, sourceBlockID, importedID string,
) (map[string]workspaceImportArchiveTimes, error) {
	if baseMode != "full" || blockType != graphBlockTypeInlineDatabase {
		return nil, nil
	}
	return withWorkspaceImportArchiveDatabaseTimes(db, nil, sourceBlockID, importedID)
}

// workspaceImportArchiveBlockTimes are the times a page's or a database
// page's block keeps, by its imported ID, read for the pass that writes it
// last, its full one: those of the database it places, or else its own
// line's; none for a line without them.
func workspaceImportArchiveBlockTimes(
	db workspaceImportArchiveQueryer, baseMode string, value archiveBlockValue, importedID string,
) (map[string]workspaceImportArchiveTimes, error) {
	times, err := workspaceImportArchiveBlockDatabaseTimes(db, baseMode, value.Type, value.ID, importedID)
	if err != nil || baseMode != "full" || len(times) > 0 {
		return times, err
	}
	kept := workspaceImportArchiveTimesOf(value.CreatedAt, value.UpdatedAt)
	if kept == nil {
		return nil, nil
	}
	return map[string]workspaceImportArchiveTimes{importedID: *kept}, nil
}

// keepWorkspaceImportDataSourceTimes gives a restored data source the times
// its line carried.
func keepWorkspaceImportDataSourceTimes(app core.App, workspaceID, sourceID string, kept *workspaceImportArchiveTimes) error {
	if kept == nil {
		return nil
	}
	_, err := app.DB().NewQuery(`UPDATE {{leafen_data_sources}} SET [[created]] = {:created}, [[updated]] = {:updated}
		WHERE [[id]] = {:id} AND [[workspace_id]] = {:workspaceId}`).
		Bind(dbx.Params{"created": kept.CreatedAt, "updated": kept.UpdatedAt, "id": sourceID, "workspaceId": workspaceID}).Execute()
	return err
}

// keepWorkspaceImportDatabaseTimes gives restored databases, and the blocks
// placing them, and restored blocks the times their lines carried, by their
// imported IDs.
func keepWorkspaceImportDatabaseTimes(app core.App, workspaceID string, times map[string]workspaceImportArchiveTimes) error {
	ids := make([]string, 0, len(times))
	for id := range times {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		params := dbx.Params{"created": times[id].CreatedAt, "updated": times[id].UpdatedAt, "id": id, "workspaceId": workspaceID}
		for _, table := range []string{"leafen_database_containers", "leafen_blocks"} {
			if _, err := app.DB().NewQuery(`UPDATE {{` + table + `}} SET [[created]] = {:created}, [[updated]] = {:updated}
				WHERE [[id]] = {:id} AND [[workspace_id]] = {:workspaceId}`).Bind(params).Execute(); err != nil {
				return err
			}
		}
	}
	return nil
}
