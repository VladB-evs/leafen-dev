package app

import (
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/reearth/ygo/crdt"
)

// What a writer saw is resolved against what is stored inside the change's
// transaction: a block's content changed from the base its writer read
// (content_graph_block_merge.go), a property's (content_graph_property_merge.go),
// and a row's place.
//
// A row a change writes carries its place — where it sits among its
// database's rows and the row it sits under — with the values it changes.
// One whose writer left it where the screen showed it (keepsPlace) keeps the
// place it has now: a value changed on a screen that hasn't heard of a move
// made elsewhere — another person's, another tab's, an agent's, or one made
// while this screen was offline and sent once it was back — doesn't put the
// row back where that screen last saw it. A row the change moves, and one
// the server doesn't have yet, takes the place it carries.

// resolveGraphWriterBases resolves the blocks' content, the properties and
// the rows' places a change's writer saw against what is stored.
func resolveGraphWriterBases(app core.App, doc *crdt.Doc, ownerID string, operations []graphOperation) ([]graphOperation, error) {
	operations, err := resolveGraphBlockContentUpdates(doc, operations)
	if err != nil {
		return nil, err
	}
	if operations, err = mergeGraphPropertyBases(app, ownerID, operations); err != nil {
		return nil, err
	}
	return keepGraphRowPlaces(app, ownerID, operations)
}

// keepGraphRowPlaces gives each row written as keeping its place the place
// it has, in a copy of the change; a row of another data source than the
// one stored keeps what it carries, refused or taken as before.
func keepGraphRowPlaces(app core.App, ownerID string, operations []graphOperation) ([]graphOperation, error) {
	resolved := operations
	copied := false
	for index, operation := range operations {
		if operation.Kind != graphOperationKindUpsertRow || operation.Row == nil || !operation.Row.KeepsPlace {
			continue
		}
		row := *operation.Row
		row.KeepsPlace = false
		stored := struct {
			Source   string `db:"data_source_id"`
			Position string `db:"position"`
			Parent   string `db:"subitem_parent_id"`
		}{}
		err := app.DB().NewQuery(`SELECT [[data_source_id]], [[position]], COALESCE([[subitem_parent_id]], '') AS [[subitem_parent_id]]
			FROM {{leafen_database_rows}} WHERE [[owner]] = {:owner} AND [[id]] = {:id}`).
			Bind(dbx.Params{"owner": ownerID, "id": row.ID}).One(&stored)
		switch {
		case errors.Is(err, sql.ErrNoRows):
		case err != nil:
			return nil, err
		case stored.Source == row.DataSourceID:
			row.Position, row.SubitemParentID = stored.Position, nil
			if stored.Parent != "" {
				parent := stored.Parent
				row.SubitemParentID = &parent
			}
		}
		if !copied {
			resolved, copied = append([]graphOperation(nil), operations...), true
		}
		resolved[index] = graphOperation{Kind: graphOperationKindUpsertRow, Row: &row}
	}
	return resolved, nil
}
