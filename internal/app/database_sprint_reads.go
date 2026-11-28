package app

// databaseSprintReads reads the rows a sprint's change rewrites, keeping the
// first read that failed: a change isn't made from a row or a relation that
// couldn't be read, as one with no sprints or no place (the change fails and
// is made again when tried again).
type databaseSprintReads struct {
	records databasePageRecords
	failed  error
}

func (reads *databaseSprintReads) fail(err error) {
	if err != nil && reads.failed == nil {
		reads.failed = err
	}
}

// relationIDs are the rows a row's relation names.
func (reads *databaseSprintReads) relationIDs(rowID, propertyID string) []string {
	cell, exists, err := loadDatabaseCellRecord(reads.records.app, reads.records.pageID, rowID, propertyID)
	if err != nil || !exists {
		reads.fail(err)
		return []string{}
	}
	ids := []string{}
	if values, ok := cell.Value.([]any); ok {
		for _, value := range values {
			if id, ok := value.(string); ok && id != "" {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// rowUpdate rewrites some of a row's values, keeping its place.
func (reads *databaseSprintReads) rowUpdate(rowID string, values map[string]graphRowValue) graphOperation {
	stored, _, err := loadDatabaseRowRecord(reads.records.app, reads.records.pageID, rowID)
	reads.fail(err)
	var parent *string
	if parentID := stored.SubitemParentID; parentID != "" {
		parent = &parentID
	}
	return graphOperation{Kind: graphOperationKindUpsertRow, Row: &graphDatabaseRow{
		ID: rowID, DataSourceID: stored.DataSourceID, SubitemParentID: parent, Position: stored.Position,
		Values: values,
	}}
}
