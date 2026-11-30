package app

import "encoding/json"

// MarshalJSON writes a filter group's filters and groups as lists, an empty
// one too, as its wire type has them. A group made of groups alone — a
// view's OR written in the view language, kept as an AND group around an OR
// group — went out as "filters": null, and every screen of its database,
// which reads the list, failed to open.
func (group databaseQueryFilterGroup) MarshalJSON() ([]byte, error) {
	type lists databaseQueryFilterGroup
	written := lists(group)
	if written.Filters == nil {
		written.Filters = []databaseQueryFilter{}
	}
	if written.Groups == nil {
		written.Groups = []databaseQueryFilterGroup{}
	}
	return json.Marshal(written)
}
