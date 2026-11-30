package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A template's look is its page's: the cover and style a person sets on the
// template's page, as on a database item's (applyDatabaseToolbarTemplateRowPresentation
// gives it to the pages made from it). A copy of a template takes them, as a
// copied database item takes its own: with a page or a database block copied,
// and duplicated from its database's templates menu. Its icon is the
// template's own. Before, every copy of a template came without them.

// copyDatabaseTemplatePageLook gives the copy of a template, which may be in
// another workspace than its source, the source page's cover and style, and
// has the copy's page hold the file its cover names. cover names that file for
// the copy when it is set (a copy into another workspace brings its own).
func copyDatabaseTemplatePageLook(
	app core.App, sourceID, sourceWorkspaceID, copyID, workspaceID string, cover func(string) (string, error),
) error {
	if _, err := app.DB().NewQuery(`
		UPDATE {{leafen_pages}} SET ` + rowPageRecordStyleSet + `
		FROM (SELECT ` + rowPageRecordStyleColumns + ` FROM {{leafen_pages}}
			WHERE [[id]]={:sourceId} AND [[workspace]]={:sourceWorkspaceId} AND [[database_template]]) AS [[source]]
		WHERE {{leafen_pages}}.[[id]]={:copyId} AND {{leafen_pages}}.[[workspace]]={:workspaceId}
			AND {{leafen_pages}}.[[database_template]]
	`).Bind(dbx.Params{
		"sourceId": sourceID, "sourceWorkspaceId": sourceWorkspaceID, "copyId": copyID, "workspaceId": workspaceID,
	}).Execute(); err != nil {
		return err
	}
	looks := []struct {
		Icon     string `db:"icon"`
		IconType string `db:"icon_type"`
		Cover    string `db:"cover"`
	}{}
	if err := app.DB().NewQuery(`
		SELECT [[icon]], [[icon_type]], [[cover]] FROM {{leafen_pages}}
		WHERE [[id]]={:id} AND [[workspace]]={:workspaceId} AND [[database_template]]
	`).Bind(dbx.Params{"id": copyID, "workspaceId": workspaceID}).All(&looks); err != nil || len(looks) != 1 {
		return err
	}
	look := looks[0]
	if _, managed := productFilePresentationID(look.Cover); !managed {
		return nil
	}
	if cover != nil {
		named, err := cover(look.Cover)
		if err != nil {
			return err
		}
		if named != look.Cover {
			look.Cover = named
			if _, err := app.DB().NewQuery(`UPDATE {{leafen_pages}} SET [[cover]]={:cover} WHERE [[id]]={:id}`).
				Bind(dbx.Params{"cover": named, "id": copyID}).Execute(); err != nil {
				return err
			}
		}
	}
	// The page's icon and cover files are held together; one no longer there
	// is held by nothing.
	for _, value := range []*string{&look.Icon, &look.Cover} {
		fileID, managed := productFilePresentationID(*value)
		if !managed {
			continue
		}
		files, err := availableGraphFileRecords(app, workspaceID, []string{fileID})
		if err != nil {
			return err
		}
		if _, available := files[fileID]; !available {
			*value = ""
		}
	}
	return replaceProductFilePageReferences(app, workspaceID, copyID, look.Icon, look.IconType, look.Cover)
}
