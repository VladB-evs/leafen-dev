package app

import "fmt"

// A people value holds a member by their ID and someone a move kept by name
// as their kept record, named by the ID they are kept by (peopleInValue). A
// query reads such an item by that ID, as the value reads everywhere else, so
// a filter naming them finds the rows they are in, and a rollup names them
// (2026-12-03: a filter "contains" the ID the public API gave for them found
// none of their rows, and "does not contain" kept every row).

// databaseQueryItemText is a list value's item as a query compares it: a
// kept person's record by their ID, anything else as written.
func databaseQueryItemText(item any) string {
	if record, ok := item.(map[string]any); ok {
		if id, _ := record["id"].(string); validImportedPeopleSourceID(id) {
			return id
		}
	}
	return fmt.Sprint(item)
}

// databaseQueryKeptItemSQL is a JSON list's item aliased item as a query's
// SQL compares it, by the same rule.
func databaseQueryKeptItemSQL(item string) string {
	return `CASE WHEN ` + item + `.[[type]] = 'object' THEN COALESCE(json_extract(` + item + `.[[value]], '$.id'), '') ELSE ` + item + `.[[value]] END`
}
