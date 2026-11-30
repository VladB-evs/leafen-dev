package app

import (
	"encoding/json"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A version's databases restored (page_history_database_content_restore.go)
// take back their rows' values as they were then, those taken away since
// back from the trash and those made since to it.

// planPageHistoryRowRestore plans each row the version had back to its
// values then, and the rows made since to the trash.
func planPageHistoryRowRestore(
	app core.App, plan *pageHistoryDatabaseRestore, owner, pageID string, types map[string]string, at int64,
) error {
	rows := []struct {
		databaseRowPageAuthority
		TrashedAt int64  `db:"trashed_at"`
		Root      string `db:"root_row_id"`
		Deleting  int    `db:"deleting"`
		AwayThen  bool   `db:"away_then"`
	}{}
	if err := app.DB().NewQuery(`
		SELECT [[row]].[[id]] AS [[row_id]], [[row]].[[owner]], [[row]].[[workspace_id]],
			[[row]].[[page_id]] AS [[container_page_id]], [[row]].[[data_source_id]], [[row]].[[position]],
			[[row]].[[subitem_parent_id]], [[row]].[[created]],
			COALESCE([[trash]].[[trashed_at]],0) AS [[trashed_at]], COALESCE([[trash]].[[root_row_id]],'') AS [[root_row_id]],
			COALESCE([[trash]].[[deleting]],0) AS [[deleting]],
			` + databaseRowAwayAtSQL("[[row]].[[id]]") + ` AS [[away_then]]
		FROM {{leafen_database_rows}} AS [[row]]
		LEFT JOIN {{leafen_database_row_trash}} AS [[trash]] ON [[trash]].[[row_id]]=[[row]].[[id]]
		WHERE [[row]].[[owner]]={:owner} AND [[row]].[[page_id]]={:pageId} AND [[row]].[[data_source_id]]={:sourceId}
		ORDER BY [[row]].[[position]],[[row]].[[id]]
	`).Bind(dbx.Params{"owner": owner, "pageId": pageID, "sourceId": plan.sourceID, "at": at}).All(&rows); err != nil {
		return err
	}
	current := map[string]map[string]pageHistoryRowValue{}
	cells := []struct {
		RowID      string `db:"row_id"`
		PropertyID string `db:"property_id"`
		Type       string `db:"type"`
		Value      string `db:"value"`
		Spans      string `db:"spans"`
	}{}
	if err := app.DB().NewQuery(`
		SELECT [[value]].[[row_id]],[[value]].[[property_id]],[[value]].[[type]],[[value]].[[value]],[[value]].[[spans]]
		FROM {{leafen_database_row_values}} AS [[value]]
		JOIN {{leafen_database_rows}} AS [[row]] ON [[row]].[[id]]=[[value]].[[row_id]]
		WHERE [[row]].[[page_id]]={:pageId} AND [[row]].[[data_source_id]]={:sourceId}
	`).Bind(dbx.Params{"pageId": pageID, "sourceId": plan.sourceID}).All(&cells); err != nil {
		return err
	}
	for _, cell := range cells {
		if current[cell.RowID] == nil {
			current[cell.RowID] = map[string]pageHistoryRowValue{}
		}
		current[cell.RowID][cell.PropertyID] = pageHistoryRowValue{
			Type: cell.Type, Value: json.RawMessage(cell.Value), Spans: json.RawMessage(cell.Spans),
		}
	}
	backRoots := map[string]struct{}{}
	for _, row := range rows {
		if row.CreatedAt > at {
			if row.TrashedAt == 0 {
				plan.rowsAway = append(plan.rowsAway, row.databaseRowPageAuthority)
			}
			continue
		}
		if row.TrashedAt != 0 && row.TrashedAt <= at {
			continue
		}
		// In trash at the version and back since: the version had it away.
		if row.AwayThen {
			if row.TrashedAt == 0 {
				plan.rowsAway = append(plan.rowsAway, row.databaseRowPageAuthority)
			}
			continue
		}
		if row.TrashedAt != 0 {
			if row.Deleting != 0 {
				continue
			}
			if _, listed := backRoots[row.Root]; !listed {
				backRoots[row.Root] = struct{}{}
				plan.rowsBack = append(plan.rowsBack, row.Root)
			}
		}
		then, err := pageHistoryRowValuesAt(app, row.RowID, at)
		if err != nil {
			return err
		}
		values, changed, err := pageHistoryRowRestoreValues(types, then, current[row.RowID])
		if err != nil {
			return err
		}
		if changed {
			plan.rows = append(plan.rows, graphOperation{Kind: graphOperationKindUpsertRow, Row: &graphDatabaseRow{
				ID: row.RowID, DataSourceID: plan.sourceID, SubitemParentID: optionalDatabaseRowParent(row.SubitemParentID),
				Position: row.Position, Values: values,
			}})
		}
	}
	return nil
}

// pageHistoryRowRestoreValues are a row's values for the properties the
// version had, as they were then: none where it had none.
func pageHistoryRowRestoreValues(
	types map[string]string, then, now map[string]pageHistoryRowValue,
) (map[string]graphRowValue, bool, error) {
	values := map[string]graphRowValue{}
	changed := false
	for propertyID, valueType := range types {
		if databaseRowPageComputedValueTypes[valueType] {
			continue
		}
		cell, found := then[propertyID]
		value := graphRowValue{Type: valueType, Value: graphRowValueCleared}
		if found && cell.Type == valueType {
			value.Value = cell.Value
			if len(cell.Spans) > 0 && json.Unmarshal(cell.Spans, &value.Spans) != nil {
				return nil, false, errDatabaseRowPageValuesInvalid
			}
		}
		values[propertyID] = value
		current, has := now[propertyID]
		if !pageHistoryRowValueSame(value, current, has) {
			changed = true
		}
	}
	return values, changed, nil
}

func pageHistoryRowValueSame(value graphRowValue, current pageHistoryRowValue, has bool) bool {
	empty := func(raw json.RawMessage) bool {
		return len(raw) == 0 || pageHistorySameJSON(string(raw), "null") || pageHistorySameJSON(string(raw), `""`) ||
			pageHistorySameJSON(string(raw), "[]")
	}
	if !has || empty(current.Value) {
		return empty(value.Value)
	}
	if current.Type != value.Type || !pageHistorySameJSON(string(current.Value), string(value.Value)) {
		return false
	}
	spans, _ := json.Marshal(value.Spans)
	if len(value.Spans) == 0 {
		spans = nil
	}
	return empty(current.Spans) && len(spans) == 0 || pageHistorySameJSON(string(current.Spans), string(spans))
}
