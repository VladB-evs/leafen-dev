package app

import (
	"encoding/json"
	"errors"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A formula an agent writes — CREATE TABLE's, ADD COLUMN's or ALTER COLUMN
// … SET FORMULA's — is checked as the public API checks one
// (notionFormulaKept) against the data source's other properties as the
// call leaves them, a related page's as its source has them
// (mcpFormulaScopeTypes), and kept as that check keeps it, text in single
// quotes in double ones. One naming what isn't there, or that doesn't read,
// is refused, naming its problems, as Notion's API refuses it, and nothing
// of the call is made (one with type problems alone is kept, mcpFormulaKept):
// saved as written, ifs(Subcriterium == "T1", 12, …) — a property named
// bare, as the screen shows a formula's properties — answered as a success
// and read 0 on every row, its problem seen only in the screen's formula
// editor.

// keepMCPFormulas checks and keeps the formulas the operations write for a
// data source (written, by property ID), scope being its properties as the
// operations leave them.
func keepMCPFormulas(
	app core.App, dataSourceID string, operations []graphOperation, scope []notionFormulaCheckProperty, written map[string]bool,
) error {
	for index := range operations {
		property := operations[index].Property
		if operations[index].Kind != graphOperationKindUpsertProperty || property == nil ||
			property.Type != graphValueTypeFormula || !written[property.ID] {
			continue
		}
		config := map[string]any{}
		if json.Unmarshal(property.Config, &config) != nil {
			return graphStructureAuthorityError()
		}
		expression, _ := config["formula"].(string)
		others := make([]notionFormulaCheckProperty, 0, len(scope))
		for _, other := range scope {
			if other.ID != property.ID {
				others = append(others, other)
			}
		}
		types, pages := mcpFormulaScopeTypes(others, dataSourceID, notionFormulaRelatedLoader(app))
		kept, err := mcpFormulaKept(expression, property.Name, types, pages)
		if err != nil {
			return mcpFormulaRefusal(err)
		}
		config["formula"] = kept
		encoded, err := json.Marshal(config)
		if err != nil {
			return err
		}
		changed := *property
		changed.Config = encoded
		operations[index].Property = &changed
	}
	return nil
}

// keepMCPNewSourceFormulas checks and keeps the formulas a new data
// source's operations write (notion-create-database's schema), against the
// properties they make, once making them (made) went well.
func keepMCPNewSourceFormulas(app core.App, dataSourceID string, operations []graphOperation, made error) error {
	if made != nil {
		return made
	}
	scope, written := notionFormulaNewSourceScope(operations), map[string]bool{}
	for _, property := range scope {
		written[property.ID] = property.Type == graphValueTypeFormula
	}
	return keepMCPFormulas(app, dataSourceID, operations, scope, written)
}

// mcpFormulaScopeTypes are the scope's types in a formula, as the public
// API's check reads them, and the pages a formula reads as a stored one's
// are read: a related page's property is of what its own source has, so
// prop("Phases").map(current.prop("Cost")).sum() checks, as the screen's
// editor and every agent wrote one before — the public API refuses another
// source's names in a formula it writes, as Notion's does
// (notionFormulaRequestPages), which here would refuse what works today.
func mcpFormulaScopeTypes(scope []notionFormulaCheckProperty, own string, related notionFormulaRelated) (map[string]string, notionFormulaPages) {
	types, _ := notionFormulaScopeTypes(scope, own, related)
	return types, newNotionFormulaPropertyKinds(scope).withSources(own, related).storedPage
}

// mcpFormulaKept is the formula kept for one an agent writes, as the public
// API keeps it (notionFormulaKept), or its refusal; one whose problems are
// all of the values' types is kept as written, as before: the check reads
// some values narrower than the screen works them out — a rollup showing
// its numbers as they are is text to it, so prop("Costs").sum() would be
// refused while every row works it out —, and the screen's editor saves
// such a formula too. A name it doesn't know, a function, a call's count of
// values or one that doesn't read is refused.
func mcpFormulaKept(expression, label string, types map[string]string, pages notionFormulaPages) (string, error) {
	kept, err := notionFormulaKept(expression, label, types, pages)
	if err == nil {
		return kept, nil
	}
	reading := notionFormulaRead(expression)
	if reading.strict == nil {
		return "", err
	}
	checker := &notionFormulaChecker{properties: types, pages: pages}
	checker.check(reading.strict, map[string]string{})
	for _, problem := range checker.problems {
		for _, refused := range mcpFormulaRefusedProblems {
			if strings.Contains(problem, refused) {
				return "", err
			}
		}
	}
	if fault := notionFormulaLeafenFault(expression); fault != "" || len(checker.problems) == 0 {
		return "", err
	}
	return expression, nil
}

// mcpFormulaRefusedProblems are the check's problems that refuse an agent's
// formula: what it names that isn't there, and calls that don't fit.
var mcpFormulaRefusedProblems = []string{
	" is not defined.", "There's no property called ", "Cannot find function ", "A name belongs here.",
	"Too many arguments for ", " is short of arguments", "Regular expressions can't repeat",
}

// mcpFormulaRefusal says why a formula was refused; a name the formula
// doesn't know says how a property is named in one.
func mcpFormulaRefusal(err error) error {
	var refusal *notionDatabaseRowPageRequestError
	if !errors.As(err, &refusal) {
		return err
	}
	said := refusal.message
	if strings.Contains(said, " is not defined.") {
		said += ` A formula names a property as prop("Name"), whatever the screen shows.`
	}
	return mcpInvalid("%s Nothing was changed", said)
}

// mcpFormulaScope is a data source's properties for keepMCPFormulas.
func mcpFormulaScope(properties []storedMCPDataSourceProperty) []notionFormulaCheckProperty {
	scope := make([]notionFormulaCheckProperty, 0, len(properties))
	for _, property := range properties {
		scope = append(scope, notionFormulaCheckProperty{ID: property.ID, Name: property.Name, Type: property.Type, Config: property.Config})
	}
	return scope
}
