package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A database's own name, description or icon changed through PATCH
// /v1/databases edits none of its times, as Notion's: the database's, its
// child_database block's and its data source's last_edited_time stay where
// they were, a full-page database's and an inline one's alike (seen
// 2026-12-02 through the API, each change at two times or more, the times
// read at once and 20 s later), though the same name or icon changed through
// PATCH /v1/data_sources moves all three, as a change of its properties does
// (database_schema_edit_time.go). The change still renames the source the
// database is named by and keeps its full-page name on its block
// (full_page_database_own_name.go); those writes leave the times as they
// stood before it.

// databaseEditTimes are a database's times as they stood before a change:
// its own, its block's with who last edited it, and its own sources'.
type databaseEditTimes struct {
	captured  bool
	container struct {
		ID      string `db:"id"`
		Updated int64  `db:"updated"`
		BlockID string `db:"block_id"`
	}
	block struct {
		Updated      int64  `db:"updated"`
		LastEditedBy string `db:"last_edited_by"`
	}
	sources []struct {
		ID      string `db:"id"`
		Updated int64  `db:"updated"`
	}
}

// capture reads a database's times before the change, in its transaction.
func (kept *databaseEditTimes) capture(app core.App, containerID string) error {
	*kept = databaseEditTimes{}
	if err := app.DB().NewQuery(`
		SELECT [[id]], [[updated]], [[block_id]] FROM {{leafen_database_containers}} WHERE [[id]] = {:id}
	`).Bind(dbx.Params{"id": containerID}).One(&kept.container); err != nil {
		return err
	}
	if err := app.DB().NewQuery(`
		SELECT [[updated]], [[last_edited_by]] FROM {{leafen_blocks}} WHERE [[id]] = {:id}
	`).Bind(dbx.Params{"id": kept.container.BlockID}).One(&kept.block); err != nil {
		return err
	}
	if err := app.DB().NewQuery(`
		SELECT [[source]].[[id]], [[source]].[[updated]] FROM {{leafen_data_sources}} AS [[source]]
		JOIN {{leafen_database_container_sources}} AS [[member]] ON [[member]].[[data_source_id]] = [[source]].[[id]]
		WHERE [[member]].[[container_id]] = {:id} AND [[member]].[[source_container_id]] = ''
	`).Bind(dbx.Params{"id": containerID}).All(&kept.sources); err != nil {
		return err
	}
	kept.captured = true
	return nil
}

// restore puts the times back after the change's writes, in its
// transaction; it changes nothing of the page's graph.
func (kept *databaseEditTimes) restore(app core.App) (bool, error) {
	if !kept.captured {
		return false, nil
	}
	if _, err := app.DB().NewQuery(`
		UPDATE {{leafen_database_containers}} SET [[updated]] = {:updated} WHERE [[id]] = {:id} AND [[updated]] != {:updated}
	`).Bind(dbx.Params{"id": kept.container.ID, "updated": kept.container.Updated}).Execute(); err != nil {
		return false, err
	}
	if _, err := app.DB().NewQuery(`
		UPDATE {{leafen_blocks}} SET [[updated]] = {:updated}, [[last_edited_by]] = {:by}
		WHERE [[id]] = {:id} AND ([[updated]] != {:updated} OR [[last_edited_by]] != {:by})
	`).Bind(dbx.Params{"id": kept.container.BlockID, "updated": kept.block.Updated, "by": kept.block.LastEditedBy}).Execute(); err != nil {
		return false, err
	}
	for _, source := range kept.sources {
		if _, err := app.DB().NewQuery(`
			UPDATE {{leafen_data_sources}} SET [[updated]] = {:updated} WHERE [[id]] = {:id} AND [[updated]] != {:updated}
		`).Bind(dbx.Params{"id": source.ID, "updated": source.Updated}).Execute(); err != nil {
			return false, err
		}
	}
	return false, nil
}
