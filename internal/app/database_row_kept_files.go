package app

import (
	"encoding/json"
	"errors"
	"sort"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A database page that becomes a page keeps its files values with its other
// values (database_row_kept_values.go), and the files they name wait with
// them for its return. No reference row holds them — a reference is what a
// page or a row shows now — so every rule asking who holds a file asks here
// too: the cleanup of files nothing holds lets them be, one it had already
// scheduled is dropped as it comes due, and a page moving to another
// workspace takes them only with the property that keeps them. A kept value
// holds its files while its property is still its data source's — in the
// trash too, as the property may come back — and lets them go the usual way
// (a wait, then the cleanup) when it is taken back, replaced or forgotten, or
// when its page, property or data source is deleted for good. Before, the
// file went five minutes after the row became a page, and the page could not
// go back into its database at all: its kept value named a file that was gone.

const databaseRowKeptFilesIndex = "idx_leafen_database_row_kept_values_files"

// databaseRowKeptFileSQL is SQL saying a kept files value names the file
// fileID and its property is still its data source's in the workspace
// workspaceID (both SQL naming a column, a parameter or a subquery); narrow
// is more SQL on [[kept]] and [[kept_property]], or "". The kept files values
// are read through their own index, which holds the values themselves.
func databaseRowKeptFileSQL(fileID, workspaceID, narrow string) string {
	return `EXISTS (SELECT 1 FROM {{leafen_database_row_kept_values}} AS [[kept]] INDEXED BY [[` + databaseRowKeptFilesIndex + `]]
		JOIN {{leafen_database_properties}} AS [[kept_property]] ON [[kept_property]].[[id]] = [[kept]].[[property_id]]
			AND [[kept_property]].[[data_source_id]] = [[kept]].[[data_source_id]]
			AND [[kept_property]].[[workspace_id]] = ` + workspaceID + `
		WHERE [[kept]].[[type]] = 'files' AND instr([[kept]].[[value]], ` + fileID + `) > 0
			AND EXISTS (SELECT 1 FROM json_each([[kept]].[[value]]) AS [[kept_item]]
				WHERE json_extract([[kept_item]].[[value]], '$.fileId') = ` + fileID + `)` + narrow + `)`
}

// ensureDatabaseRowKeptFilesIndex makes the index the kept files values are
// read by.
func ensureDatabaseRowKeptFilesIndex(app core.App) error {
	_, err := app.DB().NewQuery(`CREATE INDEX IF NOT EXISTS [[` + databaseRowKeptFilesIndex + `]]
		ON {{leafen_database_row_kept_values}} ([[page_id]], [[property_id]], [[data_source_id]], [[value]])
		WHERE [[type]] = 'files'`).Execute()
	return err
}

func validateDatabaseRowKeptFilesIndex(app core.App) error {
	found := 0
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM [[sqlite_master]] WHERE [[type]] = 'index'
		AND [[name]] = '` + databaseRowKeptFilesIndex + `'`).Row(&found); err != nil {
		return err
	}
	if found != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}

// forgetDatabaseRowKeptValues deletes the kept values where says (SQL on the
// table's columns, bound by params) and gives the files values among them,
// for releaseDatabaseRowKeptFiles once what replaces them is written.
func forgetDatabaseRowKeptValues(app core.App, where string, params dbx.Params) ([]string, error) {
	rows := []struct {
		Type  string `db:"type"`
		Value string `db:"value"`
	}{}
	if err := app.DB().NewQuery(`DELETE FROM {{leafen_database_row_kept_values}} WHERE ` + where +
		` RETURNING [[type]], [[value]]`).Bind(params).All(&rows); err != nil {
		return nil, err
	}
	files := []string{}
	for _, row := range rows {
		if row.Type == graphValueTypeFiles {
			files = append(files, row.Value)
		}
	}
	return files, nil
}

// dropDatabaseRowKeptValues forgets the kept values where says and lets go of
// the files they held.
func dropDatabaseRowKeptValues(app core.App, where string, params dbx.Params) error {
	forgotten, err := forgetDatabaseRowKeptValues(app, where, params)
	if err != nil {
		return err
	}
	return releaseDatabaseRowKeptFiles(app, forgotten)
}

// releaseDatabaseRowKeptFiles lets go of the files forgotten kept files values
// named, each by its own workspace, the usual way: one something still holds
// stays, one nothing does waits and then goes. One being deleted already is
// left to that.
func releaseDatabaseRowKeptFiles(app core.App, values []string) error {
	fileIDs := databaseRowKeptFileIDs(values)
	if len(fileIDs) == 0 {
		return nil
	}
	encoded, err := json.Marshal(fileIDs)
	if err != nil {
		return err
	}
	files := []struct {
		ID        string `db:"id"`
		Workspace string `db:"workspace"`
	}{}
	if err := app.DB().NewQuery(`SELECT [[file]].[[id]], [[file]].[[workspace]] FROM {{leafen_files}} AS [[file]]
		WHERE [[file]].[[id]] IN (SELECT [[value]] FROM json_each({:ids}))
			AND NOT EXISTS (SELECT 1 FROM {{leafen_file_reference_cleanups}} AS [[cleanup]]
				WHERE [[cleanup]].[[file_id]] = [[file]].[[id]] AND [[cleanup]].[[status]] = {:cleaning})`).
		Bind(dbx.Params{"ids": string(encoded), "cleaning": fileReferenceCleanupStatusCleanupPending}).All(&files); err != nil {
		return err
	}
	byWorkspace := map[string][]string{}
	for _, file := range files {
		byWorkspace[file.Workspace] = append(byWorkspace[file.Workspace], file.ID)
	}
	workspaces := make([]string, 0, len(byWorkspace))
	for workspaceID := range byWorkspace {
		workspaces = append(workspaces, workspaceID)
	}
	sort.Strings(workspaces)
	for _, workspaceID := range workspaces {
		if err := reconcileProductFileReferenceLifecycle(app, workspaceID, byWorkspace[workspaceID]); err != nil {
			return err
		}
	}
	return nil
}

// databaseRowKeptFileIDs are the stored files the files values name.
func databaseRowKeptFileIDs(values []string) []string {
	fileIDs := []string{}
	for _, value := range values {
		items := []struct {
			FileID string `json:"fileId"`
		}{}
		if json.Unmarshal([]byte(value), &items) != nil {
			continue
		}
		for _, item := range items {
			if item.FileID != "" {
				fileIDs = append(fileIDs, item.FileID)
			}
		}
	}
	if len(fileIDs) == 0 {
		return nil
	}
	return uniqueStrings(fileIDs)
}

// databaseRowKeptFilesWhole is a kept files value with only the files still
// whole in the workspace, and linked files as they were; false when it named
// files and none is left, so the page comes back with the property empty
// rather than naming a file that is gone (a kept value written before its
// files were held, whose file the cleanup took).
func databaseRowKeptFilesWhole(app core.App, workspaceID string, raw json.RawMessage) (json.RawMessage, bool, error) {
	items := []json.RawMessage{}
	if json.Unmarshal(raw, &items) != nil || len(items) == 0 {
		return raw, true, nil
	}
	named, stored := make([]string, len(items)), []string{}
	for index, item := range items {
		file := struct {
			FileID string `json:"fileId"`
		}{}
		if json.Unmarshal(item, &file) == nil && file.FileID != "" {
			named[index] = file.FileID
			stored = append(stored, file.FileID)
		}
	}
	whole, err := availableGraphFileRecords(app, workspaceID, uniqueStrings(stored))
	if err != nil {
		return nil, false, err
	}
	kept := make([]json.RawMessage, 0, len(items))
	for index, item := range items {
		if _, there := whole[named[index]]; named[index] == "" || there {
			kept = append(kept, item)
		}
	}
	if len(kept) == len(items) {
		return raw, true, nil
	}
	if len(kept) == 0 {
		return nil, false, nil
	}
	encoded, err := json.Marshal(kept)
	return encoded, err == nil, err
}
