package app

import (
	"encoding/json"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A file a database template presets in a files property is the template's:
// before, only an archive import referenced it, and the cleanup of files
// never attached deleted the others a day after their upload. Triggers on the
// templates keep a reference for each file of the workspace their values
// name, so every write of a template — made, edited, duplicated, copied or
// imported — keeps them; the migration references those already stored, which
// takes back their scheduled deletion. A copy within its workspace makes no
// copies of them and its templates go on naming them; a copy into another
// workspace brings those its maker may read with the templates' sources
// (takePageDuplicationDatabasePageFiles) and its templates name those copies,
// without the ones it brought none of (remapDatabaseTemplateCopyFiles). Before,
// a template copied into another workspace named the files of the one it came
// from, which its own workspace can't open.

// databaseTemplateFileReferenceSQL inserts the references of the files a
// template's values name: the template's columns named by source, read from
// from ("" in a trigger, the templates' table for those stored).
func databaseTemplateFileReferenceSQL(source, from string) string {
	return `INSERT OR IGNORE INTO {{leafen_file_references}}
		([[workspace_id]],[[page_id]],[[owner_kind]],[[owner_id]],[[property_id]],[[file_id]])
	SELECT ` + source + `[[workspace_id]], ` + source + `[[page_id]], 'database_template', ` + source + `[[id]],
		[[property]].[[key]], {{leafen_files}}.[[id]]
	FROM ` + from + `json_each(CASE WHEN json_valid(` + source + `[[properties_json]]) THEN ` + source + `[[properties_json]] ELSE '{}' END) AS [[property]]
	CROSS JOIN json_each(CASE
		WHEN [[property]].[[type]] = 'array' THEN [[property]].[[value]]
		WHEN [[property]].[[type]] = 'object' AND json_type([[property]].[[value]], '$.value') = 'array'
			THEN json_extract([[property]].[[value]], '$.value')
		ELSE '[]' END) AS [[item]]
	CROSS JOIN {{leafen_files}}
	WHERE {{leafen_files}}.[[id]] = CASE WHEN [[item]].[[type]] = 'object' THEN json_extract([[item]].[[value]], '$.fileId') END
		AND {{leafen_files}}.[[workspace]] = ` + source + `[[workspace_id]]`
}

// databaseTemplateFileCleanupSQL takes back the scheduled deletion of the
// files a trigger just referenced, as a reference written by the server does.
const databaseTemplateFileCleanupSQL = `DELETE FROM {{leafen_file_reference_cleanups}}
	WHERE [[status]] = 'pending' AND [[file_id]] IN (SELECT [[file_id]] FROM {{leafen_file_references}}
		WHERE [[workspace_id]] = NEW.[[workspace_id]] AND [[page_id]] = NEW.[[page_id]]
			AND [[owner_kind]] = 'database_template' AND [[owner_id]] = NEW.[[id]])`

const databaseTemplateFileReferenceRemoval = `DELETE FROM {{leafen_file_references}}
	WHERE [[workspace_id]] = OLD.[[workspace_id]] AND [[page_id]] = OLD.[[page_id]]
		AND [[owner_kind]] = 'database_template' AND [[owner_id]] = OLD.[[id]]`

var databaseTemplateFileReferenceTriggers = []string{
	"leafen_database_template_file_references_INSERT",
	"leafen_database_template_file_references_UPDATE",
	"leafen_database_template_file_references_DELETE",
}

// ensureDatabaseTemplateFileReferences keeps the files database templates
// preset referenced.
func ensureDatabaseTemplateFileReferences(app core.App) error {
	for _, statement := range []string{
		`CREATE TRIGGER IF NOT EXISTS {{leafen_database_template_file_references_INSERT}}
		AFTER INSERT ON {{leafen_database_templates}}
		BEGIN ` + databaseTemplateFileReferenceSQL("NEW.", "") + `; ` + databaseTemplateFileCleanupSQL + `; END`,
		// Its values alone: the references an import gives its body stay.
		`CREATE TRIGGER IF NOT EXISTS {{leafen_database_template_file_references_UPDATE}}
		AFTER UPDATE OF [[properties_json]] ON {{leafen_database_templates}}
		BEGIN ` + databaseTemplateFileReferenceRemoval + ` AND [[property_id]] != ''; ` +
			databaseTemplateFileReferenceSQL("NEW.", "") + `; ` + databaseTemplateFileCleanupSQL + `; END`,
		`CREATE TRIGGER IF NOT EXISTS {{leafen_database_template_file_references_DELETE}}
		AFTER DELETE ON {{leafen_database_templates}}
		BEGIN ` + databaseTemplateFileReferenceRemoval + `; END`,
		databaseTemplateFileReferenceSQL("{{leafen_database_templates}}.", "{{leafen_database_templates}} CROSS JOIN "),
		`DELETE FROM {{leafen_file_reference_cleanups}} WHERE [[status]] = 'pending' AND EXISTS (
			SELECT 1 FROM {{leafen_file_references}} [[reference]]
			WHERE [[reference]].[[file_id]] = {{leafen_file_reference_cleanups}}.[[file_id]]
				AND [[reference]].[[owner_kind]] = 'database_template')`,
	} {
		if _, err := app.DB().NewQuery(statement).Execute(); err != nil {
			return err
		}
	}
	return nil
}

func validateDatabaseTemplateFileReferences(app core.App) error {
	for _, name := range databaseTemplateFileReferenceTriggers {
		found := 0
		if err := app.DB().NewQuery(`SELECT COUNT(*) FROM [[sqlite_master]] WHERE [[type]] = 'trigger'
			AND [[name]] = '` + name + `'`).Row(&found); err != nil {
			return err
		}
		if found != 1 {
			return errors.New(errorCodeSchemaMigrationHistoryInvalid)
		}
	}
	return nil
}

// databaseTemplatePresetFiles are the files of their workspace the live
// templates of dataSourceIDs preset in files properties out of the trash that
// reader may read.
func databaseTemplatePresetFiles(
	app core.App, workspaceID, ownerID string, dataSourceIDs []string, reader pageAccessSubject,
) ([]string, error) {
	if len(dataSourceIDs) == 0 {
		return nil, nil
	}
	encoded, err := json.Marshal(dataSourceIDs)
	if err != nil {
		return nil, err
	}
	presets := []string{}
	if err := app.DB().NewQuery(`
		SELECT DISTINCT [[reference]].[[file_id]] FROM {{leafen_database_templates}} AS [[template]]
		JOIN {{leafen_file_references}} AS [[reference]] ON [[reference]].[[workspace_id]] = [[template]].[[workspace_id]]
			AND [[reference]].[[page_id]] = [[template]].[[page_id]] AND [[reference]].[[owner_kind]] = {:kind}
			AND [[reference]].[[owner_id]] = [[template]].[[id]] AND [[reference]].[[property_id]] != ''
		LEFT JOIN {{leafen_database_toolbar_template_state}} AS [[state]] ON [[state]].[[template_id]] = [[template]].[[id]]
		WHERE [[template]].[[owner]]={:ownerId} AND [[template]].[[workspace_id]]={:workspaceId}
			AND [[template]].[[data_source_id]] IN (SELECT [[value]] FROM json_each({:ids}))
			AND COALESCE([[state]].[[deleted_at]], '') = ''
			AND ` + databasePropertyNotTrashedSQL("[[reference]].[[property_id]]") + `
		ORDER BY [[reference]].[[file_id]]
	`).Bind(dbx.Params{
		"kind": productFileReferenceOwnerTemplate, "ownerId": ownerID, "workspaceId": workspaceID, "ids": string(encoded),
	}).Column(&presets); err != nil {
		return nil, err
	}
	fileIDs := []string{}
	for _, fileID := range presets {
		record, err := reader.readWorkspaceFile(app, fileID)
		if isPermissionDenied(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if workspaceFileRecordBelongsTo(record, workspaceID) {
			fileIDs = append(fileIDs, fileID)
		}
	}
	return fileIDs, nil
}

// remapDatabaseTemplateCopyFiles names, in a copied template's files value,
// the copies the job made of its files. One it made none of stays within the
// template's workspace and is left out of a copy into another workspace; a
// value that doesn't read as a list stays. The items stay as stored but for
// their file IDs: a template keeps them as they were written.
func remapDatabaseTemplateCopyFiles(
	app core.App, jobID string, crossWorkspace bool, value json.RawMessage,
) (json.RawMessage, error) {
	items := []map[string]any{}
	if json.Unmarshal(value, &items) != nil {
		return value, nil
	}
	ids := []string{}
	for _, item := range items {
		if id, _ := item["fileId"].(string); id != "" {
			ids = append(ids, id)
		}
	}
	copies, err := pageDuplicationReferenceMappings(app, jobID, "file", ids)
	if err != nil {
		return nil, err
	}
	changed := false
	kept := make([]map[string]any, 0, len(items))
	for _, item := range items {
		id, _ := item["fileId"].(string)
		target := copies[id]
		if id != "" && target == "" && crossWorkspace {
			changed = true
			continue
		}
		if target != "" && target != id {
			item["fileId"], changed = target, true
		}
		kept = append(kept, item)
	}
	if !changed {
		return value, nil
	}
	return json.Marshal(kept)
}
