package app

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A database's template named where a tool takes pages: notion-fetch reads
// one by its ID, and a data source lists it among its page_templates, but the
// writing tools looked only among pages and rows and said there was no such
// page, or that the account couldn't change it (an agent asked to trash a
// template it had just read). A template is kept in its database's template
// list, which the screen's template menu changes through the database's
// settings: the tools go the same way — notion-delete-pages moves a template
// to the trash as the menu's Delete does, notion-duplicate-page copies it into
// the list as the menu's Duplicate does — and notion-move-pages says a
// template stays with its database.

// mcpTemplateTarget is a database's template a tool was given.
type mcpTemplateTarget struct {
	ID           string `db:"id"`
	PageID       string `db:"page_id"`
	DataSourceID string `db:"data_source_id"`
	Name         string `db:"name"`
	Revision     int    `db:"revision"`
	Deleted      bool   `db:"deleted"`
}

// mcpTemplateNamed is the template an ID names, if one does.
func mcpTemplateNamed(app core.App, id string) (mcpTemplateTarget, bool, error) {
	target := mcpTemplateTarget{}
	err := app.DB().NewQuery(`
		SELECT [[template]].[[id]], [[template]].[[page_id]], [[template]].[[data_source_id]], [[template]].[[name]],
			COALESCE([[state]].[[authority_revision]], 1) AS [[revision]],
			COALESCE([[state]].[[deleted_at]], '') != '' AS [[deleted]]
		FROM {{leafen_database_templates}} [[template]]
		LEFT JOIN {{leafen_database_toolbar_template_state}} [[state]] ON [[state]].[[template_id]] = [[template]].[[id]]
		WHERE [[template]].[[id]] = {:id} LIMIT 1`).Bind(dbx.Params{"id": strings.TrimSpace(id)}).One(&target)
	if errors.Is(err, sql.ErrNoRows) {
		return target, false, nil
	}
	return target, err == nil, err
}

// mcpTemplateChange changes a template as the database's template menu does
// (deleteTemplate, duplicateTemplate), as the person, through the database's
// settings.
func mcpTemplateChange(ctx context.Context, target mcpTemplateTarget, operation databaseToolbarConfigMutationOperation) error {
	operation.TemplateID, operation.ExpectedRevision = &target.ID, &target.Revision
	path := strings.NewReplacer("{pageId}", target.PageID, "{dataSourceId}", target.DataSourceID).Replace(databaseToolbarConfigMutatePath)
	result, err := mcpNativeCall(ctx, "POST", path, "", databaseToolbarConfigMutationInput{
		RequestID: "mcp-template:" + newDiagnosticReference(), Operations: []databaseToolbarConfigMutationOperation{operation},
	})
	if err != nil {
		return err
	}
	return mcpNativeRefusal(result)
}

// mcpTemplateMoveRefusal refuses moving a template, which stays in its
// database's template list.
func mcpTemplateMoveRefusal(app core.App, ids, written []string) error {
	for index, id := range ids {
		if template, found, err := mcpTemplateNamed(app, id); err != nil {
			return failedBecause(errMCPToolFailed, err)
		} else if found {
			return mcpInvalid("%s is the template %q of a database, which stays in its database's template list: it moves only with its database", written[index], template.Name)
		}
	}
	return nil
}
