package app

import (
	"database/sql"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A bundle's blocks come to the migration with the times their workspace
// keeps, to the millisecond, as its pages do (notion_bundle_exact_times.go):
// the migration gives each block it makes the times it reads
// (notion_import_block_stamps.go), where a new workspace takes the same
// Leafen file's blocks whole. A block's time is the one the API read it from
// — its record's, a sub-page's its page's, a database's its database block's
// or, full page, its page's — and is its exact one only where the API wrote
// that time's minute.

// exactBlockTimes gives the blocks in a bundle's answer, by their Leafen IDs,
// their exact made and last changed times.
func (ids notionBundleIDs) exactBlockTimes(blocks map[string][]map[string]any) error {
	times := make(map[string][2]time.Time, len(blocks))
	records := map[string]string{}
	for id, found := range blocks {
		var created, edited time.Time
		var err error
		switch found[0]["type"] {
		case graphBlockTypeChildPage:
			if pageID, ok := normalizeNotionUUIDRequest(id); ok {
				created, edited, err = notionBundlePageRecordTimes(ids.app, pageID)
			}
		case graphBlockTypeChildDatabase:
			created, edited, err = notionBundleDatabaseBlockTimes(ids.app, id)
		default:
			if stored, ok := resolveNotionBlockID(ids.app, id); ok {
				records[stored] = id
			}
			continue
		}
		if err != nil {
			return err
		}
		times[id] = [2]time.Time{created, edited}
	}
	stored := make([]string, 0, len(records))
	for record := range records {
		stored = append(stored, record)
	}
	if err := notionBundleIDBatch(stored, func(placeholders string, params dbx.Params) error {
		rows := []struct {
			ID      string `db:"id"`
			Created int64  `db:"created"`
			Updated int64  `db:"updated"`
		}{}
		if err := ids.app.DB().NewQuery(`SELECT [[id]], [[created]], [[updated]] FROM {{leafen_blocks}}
			WHERE [[id]] IN (` + placeholders + `)`).Bind(params).All(&rows); err != nil {
			return err
		}
		for _, row := range rows {
			times[records[row.ID]] = [2]time.Time{time.UnixMilli(row.Created), time.UnixMilli(row.Updated)}
		}
		return nil
	}); err != nil {
		return err
	}
	for id, at := range times {
		for _, object := range blocks[id] {
			notionBundleExactTime(object, "created_time", at[0])
			notionBundleExactTime(object, "last_edited_time", at[1])
		}
	}
	return nil
}

// notionBundleDatabaseBlockTimes reads the times the API gives a database's
// block: its block record's, or a full-page one's page's; none for one it
// doesn't find.
func notionBundleDatabaseBlockTimes(app core.App, publicID string) (time.Time, time.Time, error) {
	identity, err := resolveNotionObjectIdentity(app, notionObjectIdentityDatabase, publicID)
	if err != nil {
		return time.Time{}, time.Time{}, nil
	}
	container, err := loadNotionDatabaseContainerRecord(app, identity.Workspace, identity.InternalID)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if container.fullPage() {
		return notionBundlePageRecordTimes(app, container.PageID)
	}
	var created, updated int64
	err = app.DB().NewQuery(`SELECT [[created]], [[updated]] FROM {{leafen_blocks}} WHERE [[id]] = {:id}`).
		Bind(dbx.Params{"id": container.BlockID}).Row(&created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, time.Time{}, nil
	}
	return time.UnixMilli(created), time.UnixMilli(updated), err
}
