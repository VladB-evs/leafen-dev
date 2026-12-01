package app

import (
	"encoding/json"
	"sort"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Reverting a connection's changes takes a row's values back into the
// properties they were written to wherever those still keep their cells: in
// the row's database, or in its Deleted properties, so restoring one brings
// its values back as they were before the connection. A property deleted for
// good since, or one the row's database no longer has (the row moved to
// another), is left, and the revert names it as changed afterwards, as it
// names a row gone since; the rest of the revert goes on. Both steps that
// write values — a database page's own (revertDatabaseRowPageValues) and the
// rows of a page's databases (revertPageHistoryRows) — know their properties
// so. A revert whose only values were left so used to be refused with
// "Check the content change details." after its page's part was done, and
// the property link check refused the rows of a property deleted for good.

// pageHistoryRevertPropertyTypes are, by ID, the types of those of
// propertyIDs the data source still keeps cells for: its properties, those in
// its Deleted properties among them, and not one being deleted for good.
func pageHistoryRevertPropertyTypes(
	app core.App, authority databaseRowPageAuthority, propertyIDs map[string]struct{},
) (map[string]string, error) {
	types := map[string]string{}
	if len(propertyIDs) == 0 {
		return types, nil
	}
	encoded, err := databaseMutationIDJSON(propertyIDs)
	if err != nil {
		return nil, err
	}
	properties := []struct {
		ID   string `db:"id"`
		Type string `db:"type"`
	}{}
	if err := app.DB().NewQuery(`
		SELECT [[property]].[[id]], [[property]].[[type]] FROM {{leafen_database_properties}} AS [[property]]
		WHERE [[property]].[[owner]]={:ownerId} AND [[property]].[[workspace_id]]={:workspaceId}
			AND [[property]].[[data_source_id]]={:dataSourceId}
			AND [[property]].[[id]] IN (SELECT [[value]] FROM json_each({:propertyIds}))
			AND NOT EXISTS (SELECT 1 FROM {{leafen_database_property_trash}} AS [[going]]
				WHERE [[going]].[[property_id]]=[[property]].[[id]] AND [[going]].[[deleting]]!=0)
	`).Bind(dbx.Params{
		"ownerId": authority.OwnerID, "workspaceId": authority.WorkspaceID,
		"dataSourceId": authority.DataSourceID, "propertyIds": encoded,
	}).All(&properties); err != nil {
		return nil, err
	}
	for _, property := range properties {
		types[property.ID] = property.Type
	}
	return types, nil
}

// databaseRowPageRevertValues plans a database page's own values a revert
// names, each back to what it was, as its values route takes them, beside
// the properties it leaves for being gone, sorted. A computed property is
// left as it is; a relation is not one.
func databaseRowPageRevertValues(
	app core.App, authority databaseRowPageAuthority, stored map[string]pageHistoryRowValue,
) (map[string]graphRowValue, []string, error) {
	named := make(map[string]struct{}, len(stored))
	for propertyID := range stored {
		named[propertyID] = struct{}{}
	}
	types, err := pageHistoryRevertPropertyTypes(app, authority, named)
	if err != nil {
		return nil, nil, err
	}
	values, gone := map[string]graphRowValue{}, []string{}
	for propertyID, cell := range stored {
		propertyType, kept := types[propertyID]
		if !kept {
			gone = append(gone, propertyID)
			continue
		}
		// A relation goes back as its other values do; the person's say over
		// it is asked after (leavePageHistoryRelations).
		if !pageHistoryValueRestorable(propertyType) {
			continue
		}
		value := graphRowValue{Type: propertyType, Value: graphRowValueCleared}
		if cell.Type == propertyType {
			value.Value = cell.Value
			if len(cell.Spans) > 0 && json.Unmarshal(cell.Spans, &value.Spans) != nil {
				return nil, nil, errDatabaseRowPageValuesInvalid
			}
		}
		values[propertyID] = value
	}
	sort.Strings(gone)
	return values, gone, nil
}

// leavePageHistoryRevertGoneValues takes out of a row's values those whose
// properties are gone since, and answers them, sorted.
func leavePageHistoryRevertGoneValues(
	app core.App, authority databaseRowPageAuthority, values map[string]graphRowValue,
) ([]string, error) {
	named := make(map[string]struct{}, len(values))
	for propertyID := range values {
		named[propertyID] = struct{}{}
	}
	types, err := pageHistoryRevertPropertyTypes(app, authority, named)
	if err != nil {
		return nil, err
	}
	gone := []string{}
	for propertyID := range values {
		if _, kept := types[propertyID]; !kept {
			gone = append(gone, propertyID)
			delete(values, propertyID)
		}
	}
	sort.Strings(gone)
	return gone, nil
}

// keepPageHistoryRevertGoneValues names in the plan the values a revert
// left for their properties being gone, under prefix: the page's own field
// ("values.…"), or a row's of its databases ("〈row〉/values.…").
func keepPageHistoryRevertGoneValues(plan *pageHistoryRevertPlan, prefix string, gone []string) {
	keepPageHistoryRevertValues(plan, prefix, gone, pageHistoryRevertChangedLater)
}

// keepPageHistoryRevertValues names in the plan values a revert left, under
// prefix, for reason.
func keepPageHistoryRevertValues(plan *pageHistoryRevertPlan, prefix string, propertyIDs []string, reason string) {
	for _, propertyID := range propertyIDs {
		plan.Kept = append(plan.Kept, pageHistoryRevertKept{Field: prefix + "values." + propertyID, Reason: reason})
	}
}
