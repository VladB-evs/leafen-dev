package app

import (
	"context"
	"database/sql"
	"errors"
	"sort"
)

// Reverting a connection's changes takes back what they did to the rows of
// the page's databases, as a version's restore does: a row they added goes to
// the trash, one they removed comes back from it, and one they edited takes
// the values they changed back. A row someone else changed afterwards is kept
// as it is, and the revert names it, as it names a value whose property is
// gone since (page_history_revert_gone.go). Each row is found where it is
// now (page_history_revert_rows_now.go).

// pageHistoryRevertRow is what the reverted versions did to a row.
type pageHistoryRevertRow struct {
	// Change is their first change to it, and Trashed whether they left it in
	// the trash.
	Change  string
	Trashed bool
	// Types are the properties they edited, by ID, and Before those as they were.
	Types  map[string]string
	Before map[string]pageHistoryRowValue
	// At is the moment of their last change to it.
	At   int64
	open bool
}

// notePageHistoryRevertRow keeps a version's change to a row: a reverted
// version's opens or adds to what is to be taken back, another's closes it, as
// does a reverted one from before changes kept the values they replaced.
func notePageHistoryRevertRow(rows map[string]*pageHistoryRevertRow, change pageHistoryRowChange, reverted bool, at int64) {
	row := rows[change.ID]
	if !reverted || len(change.Values) > 0 && change.Before == nil {
		if row != nil {
			row.open = false
		}
		return
	}
	if row == nil || !row.open {
		row = &pageHistoryRevertRow{Change: change.Change, Types: map[string]string{}, Before: map[string]pageHistoryRowValue{}, open: true}
		rows[change.ID] = row
	}
	row.At = at
	switch change.Change {
	case pageHistoryChangeRowTrashed:
		row.Trashed = true
	case pageHistoryChangeRowRestored:
		row.Trashed = false
	}
	for _, value := range change.Values {
		if _, noted := row.Types[value.PropertyID]; !noted {
			row.Types[value.PropertyID] = value.Type
			row.Before[value.PropertyID] = change.Before[value.PropertyID]
		}
	}
	for propertyID, valueType := range change.Unspelled {
		if _, noted := row.Types[propertyID]; !noted {
			row.Types[propertyID] = valueType
			row.Before[propertyID] = change.Before[propertyID]
		}
	}
}

// revertPageHistoryRows carries out a plan's rows, a database at a time on
// the page holding it now, and answers how many it took back. One no
// database holds now is kept, as is one someone put in the trash since, a
// value changed since or of a property gone since, and a row on a page the
// person may not change.
func (p *pocketBaseYgoPersistence) revertPageHistoryRows(
	ctx context.Context, actorID, pageID, requestID string, plan *pageHistoryRevertPlan,
) (int, error) {
	ids := make([]string, 0, len(plan.Rows))
	for id := range plan.Rows {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	restores := map[pageHistoryRevertRowPlace]*pageHistoryDatabaseRestore{}
	asked := map[string]pageHistoryRevertHolder{}
	keep := func(field, reason string) {
		plan.Kept = append(plan.Kept, pageHistoryRevertKept{Field: field, Reason: reason})
	}
	reverted := 0
	for _, id := range ids {
		row := plan.Rows[id]
		authority, err := readDatabaseRowPageAuthority(p.app, id)
		if errors.Is(err, errDatabaseRowPageNotFound) || errors.Is(err, sql.ErrNoRows) {
			keep(id, pageHistoryRevertChangedLater)
			continue
		}
		if err != nil {
			return 0, err
		}
		holder, err := pageHistoryRevertHolderOf(p.app, actorID, authority.ContainerPageID, asked)
		if err != nil {
			return 0, err
		}
		if !holder.may {
			keep(id, pageHistoryRevertDatabase)
			continue
		}
		now, err := readPageHistoryRevertRowNow(p.app, id, row.At)
		if err != nil {
			return 0, err
		}
		place := pageHistoryRevertRowPlace{pageID: authority.ContainerPageID, sourceID: authority.DataSourceID}
		restore := restores[place]
		if restore == nil {
			restore = &pageHistoryDatabaseRestore{sourceID: authority.DataSourceID}
			restores[place] = restore
		}
		took := false
		if row.Change == pageHistoryChangeRowAdded || row.Change == pageHistoryChangeRowRestored {
			switch {
			case authority.TrashedAt != 0:
			case now.anyChangedSince():
				keep(id, pageHistoryRevertChangedLater)
			default:
				restore.rowsAway = append(restore.rowsAway, authority)
				took = true
			}
		} else {
			away := row.Trashed || row.Change == pageHistoryChangeRowRemoved
			if authority.TrashedAt != 0 && !away {
				keep(id, pageHistoryRevertChangedLater)
				continue
			}
			if away && authority.TrashedAt != 0 {
				root, err := databaseRowTrashEventRoot(authority)
				if err != nil {
					return 0, err
				}
				restore.rowsBack = append(restore.rowsBack, root)
				took = true
			}
			values, err := pageHistoryRevertRowValues(row)
			if err != nil {
				return 0, err
			}
			gone, err := leavePageHistoryRevertGoneValues(p.app, authority, values)
			if err != nil {
				return 0, err
			}
			keepPageHistoryRevertGoneValues(plan, id+"/", gone)
			keepPageHistoryRevertGoneValues(plan, id+"/", leavePageHistoryRevertChangedValues(now, values))
			unreachable, err := leavePageHistoryUnreachableRelations(p.app, actorID, holder.authorization, values, now.now)
			if err != nil {
				return 0, err
			}
			keepPageHistoryRevertValues(plan, id+"/", unreachable, pageHistoryRevertDatabase)
			if len(values) > 0 {
				restore.rows = append(restore.rows, graphOperation{Kind: graphOperationKindUpsertRow, Row: &graphDatabaseRow{
					ID: id, DataSourceID: authority.DataSourceID, SubitemParentID: optionalDatabaseRowParent(authority.SubitemParentID),
					Position: authority.Position, Values: values,
				}})
				took = true
			}
		}
		if took {
			reverted++
		}
	}
	places := make([]pageHistoryRevertRowPlace, 0, len(restores))
	for place := range restores {
		places = append(places, place)
	}
	sort.Slice(places, func(left, right int) bool {
		if places[left].pageID != places[right].pageID {
			return places[left].pageID < places[right].pageID
		}
		return places[left].sourceID < places[right].sourceID
	})
	for _, place := range places {
		if err := p.applyPageHistoryDatabaseRestore(ctx, actorID, place.pageID, requestID, *restores[place]); err != nil {
			return 0, err
		}
	}
	return reverted, nil
}
