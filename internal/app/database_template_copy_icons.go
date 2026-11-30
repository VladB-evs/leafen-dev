package app

import (
	"encoding/json"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A template's uploaded icon is a file (database_template_icon.go). A copy
// into another workspace brings it as its other files and names that one,
// without an icon where its maker may not read it, and the copy's template
// page holds it as a page holds its icon's file. Before, the copied template
// named the file of the workspace it came from, which its own workspace
// can't open.

// databaseTemplateIconFiles are the files the uploaded icons of the live
// templates of dataSourceIDs name that reader may read.
func databaseTemplateIconFiles(
	app core.App, workspaceID, ownerID string, dataSourceIDs []string, reader pageAccessSubject,
) ([]string, error) {
	if len(dataSourceIDs) == 0 {
		return nil, nil
	}
	encoded, err := json.Marshal(dataSourceIDs)
	if err != nil {
		return nil, err
	}
	icons := []string{}
	if err := app.DB().NewQuery(`
		SELECT [[template]].[[icon]] FROM {{leafen_database_templates}} AS [[template]]
		LEFT JOIN {{leafen_database_toolbar_template_state}} AS [[state]] ON [[state]].[[template_id]] = [[template]].[[id]]
		WHERE [[template]].[[owner]]={:ownerId} AND [[template]].[[workspace_id]]={:workspaceId}
			AND [[template]].[[data_source_id]] IN (SELECT [[value]] FROM json_each({:ids}))
			AND COALESCE([[state]].[[deleted_at]], '') = '' AND [[template]].[[icon]] != ''
		ORDER BY [[template]].[[id]]
	`).Bind(dbx.Params{"ownerId": ownerID, "workspaceId": workspaceID, "ids": string(encoded)}).Column(&icons); err != nil {
		return nil, err
	}
	fileIDs := []string{}
	for _, icon := range icons {
		fileID, managed := productFilePresentationID(icon)
		if !managed {
			continue
		}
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

// databaseTemplateCopyIcon is the icon a copied template takes: an uploaded
// one at the copy of its file the job made, and none into another workspace
// where it made none.
func databaseTemplateCopyIcon(app core.App, jobID string, crossWorkspace bool, icon string) (string, error) {
	fileID, managed := productFilePresentationID(icon)
	if !managed {
		return icon, nil
	}
	mappings, err := pageDuplicationReferenceMappings(app, jobID, "file", []string{fileID})
	if err != nil {
		return "", err
	}
	if target := mappings[fileID]; target != "" {
		return productFilePresentationWithID(icon, target), nil
	}
	if crossWorkspace {
		return "", nil
	}
	return icon, nil
}

// keepDatabaseTemplateIconFile has the template page of a copied template
// hold the file its uploaded icon names.
func keepDatabaseTemplateIconFile(app core.App, workspaceID, templateID, icon string) error {
	fileID, managed := productFilePresentationID(icon)
	if !managed {
		return nil
	}
	files, err := availableGraphFileRecords(app, workspaceID, []string{fileID})
	if err != nil {
		return err
	}
	if _, available := files[fileID]; !available {
		return nil
	}
	return replaceProductFilePageReferences(app, workspaceID, templateID, icon, "image", "")
}
