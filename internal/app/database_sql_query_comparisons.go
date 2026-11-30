package app

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// A query that compares a column with a value of a kind none of its values
// is runs, as SQLite runs it, and finds what SQLite finds — for = no row —
// so its answer says why in its warnings, beside the results: a checkbox
// column, whose values are '__YES__' and '__NO__' (or NULL), compared for
// equality with 1, TRUE or 'true'; a number column compared with text,
// which SQL holds equal to no number and sorts after every number
// (2026-11-29: "Done" = 1 and "Points" > '3' found no row and said nothing
// of why). A comparison is read where a column, by its name or
// a table's and its name, stands alone on one side and a value written in
// the query or given in params on the other; a column a query names again
// with AS is its own to read.

const (
	databaseSQLCheckedValue   = "__YES__"
	databaseSQLUncheckedValue = "__NO__"
)

// databaseSQLComparisonWarnings say which of a query's comparisons hold a
// column with a value of a kind none of its values is.
func databaseSQLComparisonWarnings(authorized databaseSQLAuthorizedPlan) []string {
	tokens := authorized.Plan.Tokens
	named := databaseSQLNamedWithAs(tokens)
	parameters := make(map[int]any, len(authorized.Plan.Params))
	for index, ordinal := 0, 0; index < len(tokens); index++ {
		if tokens[index].Kind == databaseSQLTokenParameter && ordinal < len(authorized.Plan.Params) {
			parameters[index] = authorized.Plan.Params[ordinal]
			ordinal++
		}
	}
	warnings, said := []string{}, map[string]bool{}
	for index, token := range tokens {
		if token.Kind != databaseSQLTokenOperator || !databaseSQLComparisonOperator(token.Text) {
			continue
		}
		equality := token.Text == "=" || token.Text == "==" || token.Text == "!=" || token.Text == "<>"
		for _, left := range []bool{true, false} {
			column, value := databaseSQLComparedColumn(tokens, index, left), databaseSQLComparedValue(tokens, index, !left)
			if column < 0 || value < 0 {
				continue
			}
			name, kind := databaseSQLColumnKind(tokens[column], authorized.Sources)
			if kind == "" || named[databaseSQLFoldName(name)] {
				continue
			}
			literal := databaseSQLComparedLiteral(tokens[value], parameters[value])
			warning := ""
			switch {
			case kind == graphValueTypeCheckbox && equality && literal.kind != "" &&
				(literal.kind != "text" || literal.text != databaseSQLCheckedValue && literal.text != databaseSQLUncheckedValue):
				warning = fmt.Sprintf("the query compares %q, a checkbox column, with %s, which none of its values is: they are '%s' when checked and '%s' or NULL when not",
					name, literal.said, databaseSQLCheckedValue, databaseSQLUncheckedValue)
			case kind == graphValueTypeNumber && literal.kind == "text":
				warning = fmt.Sprintf("the query compares %q, a number column, with %s, which SQL holds equal to no number and sorts after every number", name, literal.said)
				if _, err := strconv.ParseFloat(strings.TrimSpace(literal.text), 64); err == nil {
					warning += fmt.Sprintf("; write %s without quotes", strings.TrimSpace(literal.text))
				}
			}
			if warning != "" && !said[warning] {
				said[warning] = true
				warnings = append(warnings, warning)
			}
		}
	}
	return warnings
}

// withDatabaseSQLComparisonWarnings is a query's answer with them.
func withDatabaseSQLComparisonWarnings(output notionMCPQueryDataSourcesOutput, authorized databaseSQLAuthorizedPlan) notionMCPQueryDataSourcesOutput {
	output.Warnings = append(output.Warnings, databaseSQLComparisonWarnings(authorized)...)
	return output
}

func databaseSQLComparisonOperator(operator string) bool {
	switch operator {
	case "=", "==", "!=", "<>", "<", "<=", ">", ">=":
		return true
	}
	return false
}

// databaseSQLComparedColumn is the token of the name standing alone on one
// side of the comparison at operator (left or right of it), a table's name
// and a dot before it or not; -1 where that side is more than a name.
func databaseSQLComparedColumn(tokens []databaseSQLToken, operator int, left bool) int {
	name := func(index int) bool {
		return index >= 0 && index < len(tokens) &&
			(tokens[index].Kind == databaseSQLTokenQuotedIdentifier || tokens[index].Kind == databaseSQLTokenWord)
	}
	if left {
		column, before := operator-1, operator-2
		if before >= 0 && tokens[before].Kind == databaseSQLTokenDot {
			if !name(before - 1) {
				return -1
			}
			before -= 2
		}
		if !name(column) || !databaseSQLComparisonStartsAfter(tokens, before) {
			return -1
		}
		return column
	}
	column := operator + 1
	if name(column) && column+1 < len(tokens) && tokens[column+1].Kind == databaseSQLTokenDot {
		column += 2
	}
	if !name(column) || !databaseSQLComparisonEndsBefore(tokens, column+1) {
		return -1
	}
	return column
}

// databaseSQLComparedValue is the token of the value standing alone on one
// side of the comparison at operator: a text, a number, TRUE or FALSE, or a
// ?; -1 where that side is anything else.
func databaseSQLComparedValue(tokens []databaseSQLToken, operator int, left bool) int {
	value := operator + 1
	if left {
		value = operator - 1
	}
	if value < 0 || value >= len(tokens) {
		return -1
	}
	switch token := tokens[value]; {
	case token.Kind == databaseSQLTokenString, token.Kind == databaseSQLTokenNumber, token.Kind == databaseSQLTokenParameter,
		token.Kind == databaseSQLTokenWord && (token.Text == "TRUE" || token.Text == "FALSE"):
	default:
		return -1
	}
	if left && !databaseSQLComparisonStartsAfter(tokens, value-1) || !left && !databaseSQLComparisonEndsBefore(tokens, value+1) {
		return -1
	}
	return value
}

// databaseSQLComparisonStartsAfter is whether a comparison's side may start
// after the token at index: the query's start, a word (WHERE, AND, ON…), a
// comma or an opening parenthesis — not an operator or a value it would
// belong to.
func databaseSQLComparisonStartsAfter(tokens []databaseSQLToken, index int) bool {
	if index < 0 {
		return true
	}
	switch tokens[index].Kind {
	case databaseSQLTokenWord, databaseSQLTokenComma, databaseSQLTokenLeftParen:
		return true
	}
	return false
}

// databaseSQLComparisonEndsBefore is whether a comparison's side may end
// before the token at index: the query's end, a word but COLLATE and
// ESCAPE, which change how it compares, a comma or a closing parenthesis.
func databaseSQLComparisonEndsBefore(tokens []databaseSQLToken, index int) bool {
	if index >= len(tokens) {
		return true
	}
	switch token := tokens[index]; token.Kind {
	case databaseSQLTokenWord:
		return token.Text != "COLLATE" && token.Text != "ESCAPE"
	case databaseSQLTokenComma, databaseSQLTokenRightParen:
		return true
	}
	return false
}

// databaseSQLColumnKind is the column a name names, by its name as fetch's
// table gives it, and its kind where its values are of one: a checkbox's
// '__YES__' and '__NO__', or a number's (a number property's, or a unique
// ID's without a prefix); "" for another, or where the query's sources give
// the name to columns of different kinds.
func databaseSQLColumnKind(token databaseSQLToken, sources []databaseSQLAuthorizedSource) (string, string) {
	name, kind := "", ""
	for _, source := range sources {
		for _, column := range source.Columns {
			matches := column.Name == token.Text || column.Written != "" && column.Written == token.Text
			if token.Kind == databaseSQLTokenWord {
				written := token.Raw
				if written == "" {
					written = token.Text
				}
				matches = databaseSQLFoldName(column.Name) == databaseSQLFoldName(written)
			}
			if !matches {
				continue
			}
			found := ""
			switch {
			case column.Synthetic:
			case column.PropertyType == graphValueTypeCheckbox:
				found = graphValueTypeCheckbox
			case column.PropertyType == graphValueTypeNumber:
				found = graphValueTypeNumber
			case column.PropertyType == graphValueTypeUniqueID:
				if prefix, _ := column.Config["idPrefix"].(string); strings.TrimSpace(prefix) == "" {
					found = graphValueTypeNumber
				}
			}
			if name != "" && found != kind {
				return "", ""
			}
			name, kind = column.Name, found
		}
	}
	return name, kind
}

// databaseSQLComparedLiteralValue is a compared value's kind — text, number
// or bool, "" for NULL or another — its text, and how a warning names it.
type databaseSQLComparedLiteralValue struct {
	kind, text, said string
}

func databaseSQLComparedLiteral(token databaseSQLToken, parameter any) databaseSQLComparedLiteralValue {
	quoted := func(text string) string { return "'" + strings.ReplaceAll(text, "'", "''") + "'" }
	switch token.Kind {
	case databaseSQLTokenString:
		return databaseSQLComparedLiteralValue{kind: "text", text: token.Text, said: "the text " + quoted(token.Text)}
	case databaseSQLTokenNumber:
		return databaseSQLComparedLiteralValue{kind: "number", text: token.Text, said: token.Text}
	case databaseSQLTokenWord:
		return databaseSQLComparedLiteralValue{kind: "bool", text: token.Text, said: token.Text}
	}
	switch value := parameter.(type) {
	case string:
		return databaseSQLComparedLiteralValue{kind: "text", text: value, said: "the text " + quoted(value) + " given in params"}
	case bool:
		return databaseSQLComparedLiteralValue{kind: "bool", text: strconv.FormatBool(value), said: strconv.FormatBool(value) + " given in params"}
	case float64:
		text := strconv.FormatFloat(value, 'f', -1, 64)
		return databaseSQLComparedLiteralValue{kind: "number", text: text, said: text + " given in params"}
	case json.Number:
		return databaseSQLComparedLiteralValue{kind: "number", text: value.String(), said: value.String() + " given in params"}
	}
	return databaseSQLComparedLiteralValue{}
}
