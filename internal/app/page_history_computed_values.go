package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// fillPageHistoryComputedValues gives a database page's version its formulas'
// and rollups' values as its reader's screen works them out: from the
// version's own values, the related pages they name read as they are now.
// Notion's version preview shows them so (seen 2026-11-29 on a synthetic
// database: a rollup summing the version's related rows' quantities as they
// were changed after it, and a formula adding that sum to the version's
// stock). A version keeps no such value, and its preview showed the rollup
// empty and the formula worked out over an empty rollup. Values the reader
// may not see are left out before, so no formula reads them.
func fillPageHistoryComputedValues(app core.App, readerID, pageID string, response *pageHistorySnapshotResponse) error {
	if len(response.Values) == 0 {
		return nil
	}
	authority, err := loadDatabaseRowPageAuthority(app, pageID)
	if errors.Is(err, errDatabaseRowPageNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	context, err := loadDatabaseQueryContext(app, storedDatabaseQueryJob{
		PrincipalID: readerID, WorkspaceID: authority.WorkspaceID, ContentOwnerID: authority.OwnerID,
		PageID: authority.ContainerPageID, DataSourceID: authority.DataSourceID,
	})
	if err != nil {
		return err
	}
	computes := false
	for _, property := range context.Properties {
		if property.Type == graphValueTypeFormula || property.Type == graphValueTypeRollup {
			computes = true
			break
		}
	}
	if !computes {
		return nil
	}
	row := storedDatabaseQueryRow{ID: pageID, Values: make(map[string]graphRowValue, len(response.Values))}
	for id, value := range response.Values {
		row.Values[id] = graphRowValue{Type: value.Type, Value: value.Value}
	}
	dependencies, within, err := loadDatabaseRowDependencyClosure(app, authority.OwnerID, authority.ContainerPageID, row, context, nil)
	if err != nil || !within {
		return err
	}
	computed, err := computeDatabaseRowValues(row, dependencies, context)
	if err != nil {
		return err
	}
	for _, property := range context.Properties {
		if property.Type != graphValueTypeFormula && property.Type != graphValueTypeRollup {
			continue
		}
		if value, ok := computed[property.ID]; ok {
			response.Values[property.ID] = pageHistoryRowValue{Type: property.Type, Value: value.Value}
		}
	}
	return nil
}
