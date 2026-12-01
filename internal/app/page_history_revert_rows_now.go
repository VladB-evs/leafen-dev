package app

import (
	"encoding/json"
	"sort"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Reverting a connection's changes finds each row they changed where it is
// now: its database may have moved to another page since, its data source
// out to one, or the row into another database. Its change is made on the
// page holding its database now, by a person who may change that page; for
// one who may not, the row stays as it is, named as a database's own, which
// its own page undoes. The reverted page's history no longer sees a row
// whose database left it, so whether someone changed a value since is read
// from the row's own history, which follows the row wherever it goes: a
// value goes back only while it still is as the reverted changes left it,
// or is back already (a revert sent again after a later step was refused);
// another is kept, named as changed afterwards, as is a row someone put in
// the trash since and one no database holds now — its page taken out as a
// page of its own, or deleted for good. A revert after its database moved
// used to be refused for writing its rows on the page the database had left
// ("This ID is already used by content elsewhere."), and one after a row had
// left its database failed.

// pageHistoryRevertRowPlace is where a row's change is made: the page
// holding its database now, and its data source.
type pageHistoryRevertRowPlace struct {
	pageID, sourceID string
}

// pageHistoryRevertHolder is the page holding a database now as the person
// reaches it, and whether they may change it.
type pageHistoryRevertHolder struct {
	authorization pageAuthorization
	may           bool
}

// pageHistoryRevertHolderOf asks once a page whether the person may change
// the page holding a database now.
func pageHistoryRevertHolderOf(
	app core.App, actorID, holder string, asked map[string]pageHistoryRevertHolder,
) (pageHistoryRevertHolder, error) {
	if known, found := asked[holder]; found {
		return known, nil
	}
	authorization, err := authorizePageBody(app, actorID, holder, permissionWorkspaceWrite)
	if storageFailure(err) {
		return pageHistoryRevertHolder{}, err
	}
	asked[holder] = pageHistoryRevertHolder{authorization: authorization, may: err == nil}
	return asked[holder], nil
}

// pageHistoryRevertRowNow is a row as a revert finds it: its values now,
// and as the reverted changes left them by its own history.
type pageHistoryRevertRowNow struct {
	now, left map[string]pageHistoryRowValue
}

// readPageHistoryRevertRowNow reads a row's values now and as its history
// has them at the reverted changes' last moment of it.
func readPageHistoryRevertRowNow(app core.App, rowID string, at int64) (pageHistoryRevertRowNow, error) {
	left, err := pageHistoryRowValuesAt(app, rowID, at)
	if err != nil {
		return pageHistoryRevertRowNow{}, err
	}
	now, err := readPageHistoryRowValuesNow(app, rowID)
	return pageHistoryRevertRowNow{now: now, left: left}, err
}

// readPageHistoryRowValuesNow reads a row's stored values, by property.
func readPageHistoryRowValuesNow(app core.App, rowID string) (map[string]pageHistoryRowValue, error) {
	cells := []struct {
		PropertyID string `db:"property_id"`
		Type       string `db:"type"`
		Value      string `db:"value"`
		Spans      string `db:"spans"`
	}{}
	if err := app.DB().NewQuery(`
		SELECT [[property_id]], [[type]], [[value]], [[spans]] FROM {{leafen_database_row_values}} WHERE [[row_id]]={:rowId}
	`).Bind(dbx.Params{"rowId": rowID}).All(&cells); err != nil {
		return nil, err
	}
	now := make(map[string]pageHistoryRowValue, len(cells))
	for _, cell := range cells {
		value := pageHistoryRowValue{Type: cell.Type, Value: json.RawMessage(cell.Value)}
		if cell.Spans != "" {
			value.Spans = json.RawMessage(cell.Spans)
		}
		now[cell.PropertyID] = value
	}
	return now, nil
}

// changedSince is whether a value is no longer as the reverted changes left
// it, and not back already.
func (row pageHistoryRevertRowNow) changedSince(propertyID string, back graphRowValue) bool {
	current, has := row.now[propertyID]
	if pageHistoryRowValueSame(back, current, has) {
		return false
	}
	return !pageHistoryRowValuesAlike(row.left[propertyID], current, has)
}

// anyChangedSince is whether any of the row's values is no longer as the
// reverted changes left it.
func (row pageHistoryRevertRowNow) anyChangedSince() bool {
	for propertyID := range unionKeys(row.now, row.left) {
		current, has := row.now[propertyID]
		if !pageHistoryRowValuesAlike(row.left[propertyID], current, has) {
			return true
		}
	}
	return false
}

// pageHistoryRowValuesAlike is whether two stored values read the same, an
// empty one as none.
func pageHistoryRowValuesAlike(left, current pageHistoryRowValue, has bool) bool {
	value := graphRowValue{Type: left.Type, Value: left.Value}
	if len(value.Value) == 0 {
		value.Value = graphRowValueCleared
	}
	if len(left.Spans) > 0 && json.Unmarshal(left.Spans, &value.Spans) != nil {
		return false
	}
	return pageHistoryRowValueSame(value, current, has)
}

// leavePageHistoryRevertChangedValues takes out of a row's values those
// changed since the reverted changes, and answers them.
func leavePageHistoryRevertChangedValues(row pageHistoryRevertRowNow, values map[string]graphRowValue) []string {
	changed := []string{}
	for propertyID, value := range values {
		if row.changedSince(propertyID, value) {
			changed = append(changed, propertyID)
			delete(values, propertyID)
		}
	}
	sort.Strings(changed)
	return changed
}
