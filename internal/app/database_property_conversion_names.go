package app

import (
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// databasePropertyConversionNamesIn are the names a conversion by actorID
// writes its values by, with that person's time zone, and the first read of
// them the database failed: a conversion sends that up rather than write a
// cell from a name it never read.
func databasePropertyConversionNamesIn(app core.App, actorID string) (databasePropertyConversionNames, func() error) {
	failure := &databaseNamesFailure{}
	zone, zoneRead := "", false
	return databasePropertyConversionNames{
		Zone: func() string {
			if !zoneRead {
				zone, zoneRead = loadAccountTimeZone(app, actorID), true
			}
			return zone
		},
		Person: databasePropertyConversionPersonName(app, failure),
		Page:   func(id string) string { return databaseRowPageTitle(app, id) },
		Rows: func(dataSourceID string) []databasePropertyConversionRow {
			rows := []databasePropertyConversionRow{}
			if err := queryAll(app.DB().NewQuery(`
				SELECT [[row]].[[id]] AS [[id]], COALESCE([[title]].[[value]], '') AS [[title]]
				FROM {{leafen_database_rows}} AS [[row]]
				LEFT JOIN {{leafen_database_row_values}} AS [[title]]
					ON [[title]].[[row_id]] = [[row]].[[id]] AND [[title]].[[type]] = 'title'
				WHERE `+databaseSourceRowsSQL("[[row]]", "{:source}")+`
					AND NOT EXISTS (SELECT 1 FROM {{leafen_database_row_trash}} AS [[trash]] WHERE [[trash]].[[row_id]] = [[row]].[[id]])
				ORDER BY [[row]].[[position]], [[row]].[[id]]`,
			).Bind(dbx.Params{"source": dataSourceID}), &rows); err != nil {
				failure.note(err)
				return nil
			}
			for index := range rows {
				rows[index].Title = databaseRowTitleText(rows[index].Title)
			}
			return rows
		},
	}, failure.err
}

// databaseNamesFailure keeps the first read of names the database failed.
type databaseNamesFailure struct{ failed error }

func (failure *databaseNamesFailure) note(err error) {
	if failure != nil && failure.failed == nil {
		failure.failed = err
	}
}

func (failure *databaseNamesFailure) err() error { return failure.failed }

// databasePropertyConversionPersonName is a person's name, else email, as a
// conversion writes it; a read the database failed is noted in failure (nil
// for a reading that only reports).
func databasePropertyConversionPersonName(app core.App, failure *databaseNamesFailure) func(string) string {
	return func(id string) string {
		record, found, err := findRecordByID(app, "users", id)
		if err != nil {
			failure.note(err)
			return ""
		}
		if !found {
			return ""
		}
		if name := strings.TrimSpace(record.GetString("name")); name != "" {
			return name
		}
		return record.GetString("email")
	}
}
