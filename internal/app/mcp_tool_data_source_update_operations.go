package app

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The content graph changes notion-update-data-source's title and
// statements make (mcp_tool_data_source_update.go applies them): the data
// source's new title and each property they add, rename, convert or drop,
// read against the data source as it is now.

// mcpPropertyUpsertCount is how many properties the operations write.
func mcpPropertyUpsertCount(operations []graphOperation) int {
	count := 0
	for _, operation := range operations {
		if operation.Kind == graphOperationKindUpsertProperty {
			count++
		}
	}
	return count
}

// mcpDataSourceUpdateOperations are the graph changes the statements make,
// and the properties they drop.
func mcpDataSourceUpdateOperations(
	app core.App,
	principalID string,
	location mcpDataSourceLocation,
	identity mcpDataSourceUpdateIdentity,
	title string,
	statements []mcpDataSourceUpdateStatement,
) ([]graphOperation, []string, error) {
	current, err := loadMCPDataSourceLocation(app, location.ID)
	if err != nil || current.OwnerID != location.OwnerID ||
		current.WorkspaceID != location.WorkspaceID || current.PageID != location.PageID {
		return nil, nil, mcpRefusedUnlessStorage(errMCPChangedMeanwhile, err)
	}
	stored := []storedMCPDataSourceProperty{}
	if err := app.DB().NewQuery(`
		SELECT [[id]], [[name]], [[type]], [[position]], [[config]]
		FROM {{leafen_database_properties}}
		WHERE [[owner]] = {:owner} AND [[workspace_id]] = {:workspaceId}
			AND [[page_id]] = {:pageId} AND [[data_source_id]] = {:dataSourceId}
			AND ` + databasePropertyNotTrashedSQL("[[id]]") + `
		ORDER BY [[position]], [[id]] LIMIT {:limit}
	`).Bind(dbx.Params{
		"owner": location.OwnerID, "workspaceId": location.WorkspaceID,
		"pageId": location.PageID, "dataSourceId": location.ID,
		"limit": maxDatabaseQueryProperties + 1,
	}).All(&stored); err != nil {
		return nil, nil, err
	}
	if len(stored) > maxDatabaseQueryProperties || len(stored)+len(statements) > maxDatabaseQueryProperties {
		return nil, nil, errMCPToolFailed
	}
	byName := make(map[string]storedMCPDataSourceProperty, len(stored)+len(statements))
	for _, property := range stored {
		if _, duplicate := byName[property.Name]; duplicate {
			return nil, nil, graphStructureAuthorityError()
		}
		byName[property.Name] = property
	}
	operations, drops := make([]graphOperation, 0, len(statements)+1), []string{}
	// New columns' relations and rollups resolve against what is here and
	// what comes before them.
	columns, columnIDs := []mcpDatabaseSchemaProperty{}, []string{}
	for index, statement := range statements {
		if statement.Kind == mcpDataSourceStatementAdd {
			column := mcpDatabaseSchemaProperty{Name: statement.Name, Type: statement.Type}
			if statement.Column != nil {
				column = *statement.Column
			}
			columns, columnIDs = append(columns, column), append(columnIDs, identity.PropertyIDs[index])
		}
	}
	if err := resolveMCPDatabaseSchemaReferences(app, principalID, location.WorkspaceID, location.ID, columns, columnIDs, stored); err != nil {
		return nil, nil, err
	}
	resolved := map[string]mcpDatabaseSchemaProperty{}
	for index, column := range columns {
		resolved[columnIDs[index]] = column
	}
	if title != "" {
		// The name comes plain, its formatting going even with the same
		// words, as Notion's MCP title does (seen 2026-11-09).
		operations = append(operations, graphOperation{
			Kind:       graphOperationKindUpsertDataSource,
			DataSource: &graphDataSource{ID: location.ID, Title: title, TitleSpans: []graphTextSpan{}},
		})
	}
	tail := ""
	for _, property := range stored {
		tail = max(tail, property.Position)
	}
	// The statements apply in order, each to the schema the ones before it
	// left, as SQL's DDL does and as Notion's description sets none apart:
	// a property several of them change — renamed then changed, added then
	// changed, changed twice — is one change, as the last leaves it.
	at := map[string]int{}
	put := func(property storedMCPDataSourceProperty) {
		byName[property.Name] = property
		if index, seen := at[property.ID]; seen {
			operations[index] = mcpDataSourcePropertyOperation(location.ID, property)
			return
		}
		at[property.ID] = len(operations)
		operations = append(operations, mcpDataSourcePropertyOperation(location.ID, property))
	}
	// The formulas the statements write, checked once all have applied (mcp_data_source_formula_check.go).
	made, formulas := []string{}, map[string]bool{}
	writes := func(statement mcpDataSourceUpdateStatement, property storedMCPDataSourceProperty) {
		if property.Type == graphValueTypeFormula && statement.Column != nil && statement.Column.Formula != "" {
			formulas[property.ID] = true
		}
	}
	for index, statement := range statements {
		switch statement.Kind {
		case mcpDataSourceStatementAdd:
			// A column added by a name one has changes that one, as ALTER
			// COLUMN … SET does, as Notion's MCP does (seen 2026-11-14: text
			// "글A 1" made NUMBER, a select's options those listed, its IDs
			// kept).
			if property, exists := byName[statement.Name]; exists {
				if property, err = mcpAlteredDataSourceProperty(app, principalID, identity.PropertyIDs[index], property, statement); err != nil {
					return nil, nil, err
				}
				put(property)
				writes(statement, property)
				continue
			}
			position, err := databasePositionAfter(tail)
			if err != nil {
				return nil, nil, err
			}
			tail = position
			// A column added gets the settings CREATE TABLE would give it — a
			// bare STATUS Notion's three options and groups, as Notion's.
			property := storedMCPDataSourceProperty{
				ID: identity.PropertyIDs[index], Name: statement.Name, Type: statement.Type,
				Position: position, Config: string(mcpDatabaseSchemaConfig(identity.PropertyIDs[index], resolved[identity.PropertyIDs[index]])),
			}
			made = append(made, property.ID)
			put(property)
			writes(statement, property)
		case mcpDataSourceStatementRename:
			property, exists := byName[statement.Name]
			if !exists {
				return nil, nil, mcpPropertyMissing(statement.Name)
			}
			// A name another column has takes the first free number, its own
			// counting as taken, as Notion's MCP does (seen 2026-11-14:
			// "텍스트" to "글A" beside "글A" … "글A 3" became "글A 4") and
			// as the server names it (distinguishDatabasePropertyNames).
			name := statement.NewName
			if name != statement.Name {
				taken := map[string]bool{}
				for other := range byName {
					taken[other] = true
				}
				name = distinctDatabasePropertyName(name, taken)
			}
			delete(byName, statement.Name)
			property.Name = name
			if identity.Renamed != nil {
				identity.Renamed[property.ID] = statement.NewName
			}
			put(property)
		case mcpDataSourceStatementAlter:
			property, exists := byName[statement.Name]
			if !exists {
				return nil, nil, mcpPropertyMissing(statement.Name)
			}
			if property, err = mcpAlteredDataSourceProperty(app, principalID, identity.PropertyIDs[index], property, statement); err != nil {
				return nil, nil, err
			}
			put(property)
			writes(statement, property)
		case mcpDataSourceStatementDrop:
			// The title stays; the rest goes to the trash, where people can bring it back.
			property, exists := byName[statement.Name]
			if !exists {
				return nil, nil, mcpPropertyMissing(statement.Name)
			}
			if property.Type == graphValueTypeTitle {
				return nil, nil, graphInputError(errorCodeGraphInvalid, "The title property can't be dropped.")
			}
			delete(byName, statement.Name)
			drops = append(drops, property.ID)
		default:
			return nil, nil, graphInputError(errorCodeGraphInvalid, "Check the database change details.")
		}
	}
	left := make([]storedMCPDataSourceProperty, 0, len(byName))
	for _, property := range byName {
		left = append(left, property)
	}
	slices.SortFunc(left, func(a, b storedMCPDataSourceProperty) int {
		return cmp.Or(strings.Compare(a.Position, b.Position), strings.Compare(a.ID, b.ID))
	})
	if err := keepMCPFormulas(app, location.ID, operations, mcpFormulaScope(left), formulas); err != nil {
		return nil, nil, err
	}
	hidden, err := databaseNewPropertiesHiddenInTables(app, location.PageID, location.ID, made)
	if err != nil {
		return nil, nil, err
	}
	return append(operations, hidden...), drops, nil
}

func mcpDataSourcePropertyOperation(
	dataSourceID string,
	stored storedMCPDataSourceProperty,
) graphOperation {
	return graphOperation{
		Kind: graphOperationKindUpsertProperty,
		Property: &graphProperty{
			ID: stored.ID, DataSourceID: dataSourceID, Type: stored.Type,
			Name: stored.Name, Position: stored.Position, Config: json.RawMessage(stored.Config),
		},
	}
}
