package app

import (
	"fmt"
	"slices"
	"strings"
)

// A refused query says why each time it is asked, and where it names what
// isn't there, what it may have meant: the column a misspelt name is near
// ("Stauts" is "Status"), the property a select's option is of where a
// value was written in double quotes, as a name ("Status" = "Verified"
// reads "Verified" as a column), and the function a misspelt one is near.

// refused is a job its run refused. Its row keeps only that it was, not
// why, so asked again it is made anew and runs to say why again
// (admitDatabaseSQLQueryJob): the same query sent after a refusal was
// answered with the form Leafen runs alone, no longer which column wasn't
// there (2026-11-29).
func (job storedDatabaseSQLQueryJob) refused() bool {
	return job.State == databaseSQLQueryStateFailed && job.FailureCode == errorCodeDatabaseSQLQueryInvalid
}

// databaseSQLNameHint is the hint for a name no column has (as the engine
// wrote it, without a table before it): the option of a select, status or
// multi-select it names, or else the column nearest it; "" for neither.
func databaseSQLNameHint(wanted string, sources []databaseSQLAuthorizedSource) string {
	for _, same := range []func(string, string) bool{func(a, b string) bool { return a == b }, strings.EqualFold} {
		for _, source := range sources {
			for _, column := range source.Columns {
				if column.Synthetic {
					continue
				}
				switch column.PropertyType {
				case graphValueTypeSelect, graphValueTypeStatus, graphValueTypeMultiSelect:
				default:
					continue
				}
				for _, option := range mcpOptionNames(mcpPropertyOptions(column.Config)) {
					if !same(option, wanted) {
						continue
					}
					text := "'" + strings.ReplaceAll(option, "'", "''") + "'"
					if column.PropertyType == graphValueTypeMultiSelect {
						return fmt.Sprintf(" %q is an option of %q, not a column: a value goes in single quotes, as %s.", wanted, column.Name, text)
					}
					return fmt.Sprintf(" %q is an option of %q, not a column: a value goes in single quotes, as %q = %s.", wanted, column.Name, column.Name, text)
				}
			}
		}
	}
	names := []string{}
	for _, source := range sources {
		for _, column := range source.Columns {
			names = append(names, column.Name)
		}
	}
	if near := databaseSQLNearestName(wanted, names, true); near != "" {
		return fmt.Sprintf(" The column nearest %q is %q.", wanted, near)
	}
	return ""
}

// databaseSQLNearestName is the one of names nearest the name a query wrote,
// or "" where none is near enough to be what it meant: the same name in
// another case, a few letters apart — at most one in three of the shorter
// name's, a swap of two beside each other counting one — or, where holding
// counts, one holding the other (of three letters or more). Of names as
// near, the first.
func databaseSQLNearestName(wanted string, names []string, holding bool) string {
	written := []rune(strings.ToLower(wanted))
	nearest, best := "", -1
	for _, name := range names {
		folded := []rune(strings.ToLower(name))
		shorter := min(len(written), len(folded))
		distance := -1
		if string(folded) == string(written) {
			return name
		}
		if apart := databaseSQLLettersApart(written, folded); apart <= max(1, shorter/3) {
			distance = apart
		} else if holding && shorter >= 3 && (strings.Contains(string(folded), string(written)) || strings.Contains(string(written), string(folded))) {
			// After any a few letters apart, the first in the table's order:
			// "date" is "date:Due:start" before "date:Due:end".
			distance = 1 << 20
		}
		if distance >= 0 && (best < 0 || distance < best) {
			nearest, best = name, distance
		}
	}
	return nearest
}

// databaseSQLLettersApart is how many letters two names are apart: each
// added, left out or changed counts one, as does a swap of two beside each
// other (the optimal string alignment distance).
func databaseSQLLettersApart(a, b []rune) int {
	if len(a) > 64 || len(b) > 64 {
		// Names this long are far apart unless one holds the other.
		return max(len(a), len(b))
	}
	rows := make([][]int, len(a)+1)
	for i := range rows {
		rows[i] = make([]int, len(b)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			rows[i][j] = min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				rows[i][j] = min(rows[i][j], rows[i-2][j-2]+1)
			}
		}
	}
	return rows[len(a)][len(b)]
}

// declaredList names a query's data sources, as a refusal of a name in FROM
// that isn't one of them gives them: "; data_source_urls gives …".
func (walk *databaseSQLWalk) declaredList() string {
	names := make([]string, 0, len(walk.declared))
	for name := range walk.declared {
		names = append(names, fmt.Sprintf("%q", name))
	}
	if len(names) == 0 {
		return ""
	}
	slices.Sort(names)
	return "; data_source_urls gives " + strings.Join(names, ", ")
}

// databaseSQLNearestFunction is a refused function's nearest of those the
// query may call, as a refusal names it: " (the nearest it takes is
// LENGTH())", or "". Only a few letters apart: a name one holds is often
// another function (CONCAT isn't GROUP_CONCAT).
func databaseSQLNearestFunction(written string) string {
	names := make([]string, 0, len(databaseSQLAllowedFunctions))
	for name := range databaseSQLAllowedFunctions {
		names = append(names, name)
	}
	slices.Sort(names)
	if near := databaseSQLNearestName(written, names, false); near != "" {
		return fmt.Sprintf(" (the nearest it takes is %s())", near)
	}
	return ""
}
