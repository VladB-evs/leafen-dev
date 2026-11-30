package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A database in the trash of deleted databases (deleted_databases.go) may
// own sources another database takes meanwhile: a change that deletes it and
// gives one of its sources to another database on the page, in either order,
// or a block that shows one of them again. The database that takes a source
// shows it from then on; the deleted one leaves it to that database and stays
// in the trash with the rest, its block listing only them, so that it comes
// back with them and its rows. Before, the whole deleted database left the
// trash: its other sources were in no database and no trash, and nothing
// reached their rows again. Which database owns a source changes in the one
// step of database_source_membership.go; this is that step's leaving a source
// by a database in the trash.

// leaveDeletedDatabaseSources has a deleted database leave the sources a
// block shows to it and keep the rest, and tells whether it kept any; one it
// kept none of goes out of the trash whole, as its caller has it.
func leaveDeletedDatabaseSources(app core.App, stored storedDeletedDatabase, shown []string) (bool, error) {
	members := []string{}
	if err := json.Unmarshal([]byte(stored.DataSourceIDs), &members); err != nil {
		return false, err
	}
	kept := slices.DeleteFunc(slices.Clone(members), func(id string) bool { return slices.Contains(shown, id) })
	if len(kept) == 0 {
		return false, nil
	}
	if len(kept) == len(members) {
		return true, nil
	}
	content := map[string]any{}
	if err := json.Unmarshal([]byte(stored.BlockContent), &content); err != nil {
		return false, err
	}
	parsed, err := parseDatabaseContainerBlockContent(json.RawMessage(stored.BlockContent))
	if err != nil {
		return false, err
	}
	next := withDatabaseContainerMembers(content, kept, parsed.linkedMemberList())
	if err := selectDeletedDatabaseShownView(app, stored, next); err != nil {
		return false, err
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return false, err
	}
	// It goes by its first source's name, as one deleted is recorded.
	title := stored.Title
	if kept[0] != members[0] {
		err := app.DB().NewQuery(`SELECT [[title]] FROM {{leafen_data_sources}} WHERE [[id]]={:id}`).
			Bind(dbx.Params{"id": kept[0]}).Row(&title)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
	}
	keptIDs, err := json.Marshal(kept)
	if err != nil {
		return false, err
	}
	_, err = app.DB().NewQuery(`
		UPDATE {{leafen_deleted_databases}} SET [[data_source_ids]]={:members}, [[block_content]]={:content}, [[title]]={:title}
		WHERE [[block_id]]={:id}
	`).Bind(dbx.Params{
		"id": stored.BlockID, "members": string(keptIDs), "content": string(encoded), "title": title,
	}).Execute()
	return err == nil, err
}

// selectDeletedDatabaseShownView has the deleted database's block select its
// first view, by position, when the view it selected belongs to a source it
// left: brought back selecting it, its block would be refused.
func selectDeletedDatabaseShownView(app core.App, stored storedDeletedDatabase, content map[string]any) error {
	encoded, err := json.Marshal(content)
	if err != nil {
		return err
	}
	parsed, err := parseDatabaseContainerBlockContent(encoded)
	if err != nil {
		return err
	}
	views := []graphEntityReference{}
	if err := app.DB().NewQuery(`
		SELECT [[id]], [[owner]], [[page_id]], [[data_source_id]], [[container_id]], [[type]], [[config]]
		FROM {{leafen_database_views}} WHERE [[owner]] = {:owner} AND [[page_id]] = {:pageId}
		ORDER BY [[position]], [[id]]
	`).Bind(dbx.Params{"owner": stored.Owner, "pageId": stored.PageID}).All(&views); err != nil {
		return err
	}
	first := ""
	for _, view := range views {
		if !graphViewShownByContainer(view, stored.BlockID, stored.PageID, parsed) {
			continue
		}
		if view.ID == parsed.ViewID {
			return nil
		}
		if first == "" {
			first = view.ID
		}
	}
	if first != "" {
		content["viewId"] = first
	}
	return nil
}
