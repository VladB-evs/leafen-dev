package app

import (
	"fmt"
	"sort"
)

// Why a DDL statement can't change a property, named: a column added again
// by a name a property already has (ADD COLUMN by an existing name changes
// it as ALTER COLUMN does, as Notion's MCP does) was refused as "The property
// can't be converted to this type." — an agent re-adding a rollup took its
// rollup's syntax for wrong and made test columns until it guessed.

// mcpSchemaTypeWord is a property type as the statements write it: TEXT for
// text, otherwise the first name the schema takes for it.
func mcpSchemaTypeWord(graphType string) string {
	if graphType == graphValueTypeRichText {
		return "TEXT"
	}
	names := []string{}
	for name, kind := range mcpDatabaseSchemaPropertyTypes {
		if kind == graphType {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return graphType
	}
	sort.Strings(names)
	return names[0]
}

// mcpPropertyTypeChangeRefusal says why statement can’t give property its
// type: a relation's or rollup's settings aren’t changed by a statement that
// names it, no property becomes one by a type change, and the rest by the
// type change the screen allows.
func mcpPropertyTypeChangeRefusal(property storedMCPDataSourceProperty, statement mcpDataSourceUpdateStatement) error {
	from, to := mcpSchemaTypeWord(property.Type), mcpSchemaTypeWord(statement.Type)
	added := statement.Kind == mcpDataSourceStatementAdd
	lead := fmt.Sprintf("%q is a %s property", property.Name, from)
	if added {
		lead = fmt.Sprintf("A property named %q already exists, a %s, and ADD COLUMN by its name changes it as ALTER COLUMN does", property.Name, from)
	}
	computed := statement.Type == graphValueTypeRelation || statement.Type == graphValueTypeRollup
	switch {
	case computed && property.Type == statement.Type:
		return graphInputError(errorCodeGraphInvalid, fmt.Sprintf(
			"%s: a %s’s settings aren’t changed by a statement. To set it up again, DROP COLUMN %q and then ADD COLUMN it; to keep both, ADD COLUMN under another name.",
			lead, to, property.Name))
	case computed:
		return graphInputError(errorCodeGraphInvalid, fmt.Sprintf(
			"%s: no property becomes a %s by changing its type. DROP COLUMN %q first, or ADD COLUMN the %s under another name.",
			lead, to, property.Name, to))
	case added:
		return graphInputError(errorCodeGraphInvalid, fmt.Sprintf(
			"%s, and a %s can’t be converted to %s. ADD COLUMN under another name adds a new one.", lead, from, to))
	}
	return graphInputError(errorCodeGraphInvalid, fmt.Sprintf("%s and can’t be converted to %s.", lead, to))
}

// mcpPropertyMissing says a statement names no property of the database.
func mcpPropertyMissing(name string) error {
	return graphInputError(errorCodeGraphInvalid, fmt.Sprintf("This database has no property named %q.", name))
}
