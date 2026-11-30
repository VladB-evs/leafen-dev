package app

import (
	"fmt"
	"strings"
)

// A CSV's date column reads its days of two numbers ("05/11/2026") in one
// order, chosen once for the whole column. Read cell by cell — month first,
// and day first only where a cell can't be month first, as Notion's import
// reads each — one column put "05/11/2026" in May and "15/11/2026" in
// November, and the dates came in wrong without a word. A column's order is
// the one its cells allow: a cell only one order makes a day of settles the
// column. When every such cell fits both orders, the column's own date
// format decides (day/month/year or month/day/year: the property a merge
// fills, the format chosen in the import window), else the order the
// importer's screen writes a day in (csvDayFirst and dayFirst, which the
// import window sends), else month first, as Notion reads them. A column
// whose cells hold both orders reads each such cell the one way it can and
// the rest by the same tie. Such a column, and one only the screen or that
// month-first default decided, is named in the import's answer, and the
// window's preview says so before the import (web/src/lib/csvImportModel.ts
// csvColumnDayOrder reads by the same rule).

// workspaceImportCSVDayOrderNote is a date column the cells didn't settle:
// its days fit both orders, or (Mixed) some are written day first and others
// month first; DayFirst is how those that fit both were read.
type workspaceImportCSVDayOrderNote struct {
	Column   string `json:"column"`
	DayFirst bool   `json:"dayFirst,omitzero"`
	Mixed    bool   `json:"mixed,omitzero"`
}

// workspaceImportCSVColumnDayOrder is how a date column's days of two numbers
// read: day first or not, and whether the cells left it unsettled (a note to
// give, or nil).
func workspaceImportCSVColumnDayOrder(column string, cells []string, format string, screenDayFirst bool) (bool, *workspaceImportCSVDayOrderNote) {
	dayOnly, monthOnly, both := false, false, false
	for _, cell := range cells {
		for _, end := range strings.Split(cell, "→") {
			first, second, year, ok := workspaceImportCSVTwoNumberDay(end)
			if !ok {
				continue
			}
			_, monthFirst := workspaceImportCSVDateFromParts(year, first, second)
			_, dayFirst := workspaceImportCSVDateFromParts(year, second, first)
			switch {
			case monthFirst && dayFirst:
				both = true
			case dayFirst:
				dayOnly = true
			case monthFirst:
				monthOnly = true
			}
		}
	}
	if dayOnly != monthOnly {
		return dayOnly, nil
	}
	dayFirst := screenDayFirst
	switch format {
	case "day_month_year":
		dayFirst = true
	case "month_day_year":
		dayFirst = false
	}
	mixed := dayOnly && monthOnly
	if mixed || both && format != "day_month_year" && format != "month_day_year" {
		return dayFirst, &workspaceImportCSVDayOrderNote{Column: column, DayFirst: dayFirst, Mixed: mixed}
	}
	return dayFirst, nil
}

// workspaceImportCSVTwoNumberDay reads a day of two numbers and a year, one
// separator between them ("05/11/2026", "5.11.26", a time after it): its
// first and second numbers and its year, a two-digit one in this century.
func workspaceImportCSVTwoNumberDay(text string) (int, int, int, bool) {
	match := workspaceImportCSVDayMonthPattern.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil || match[2] != match[4] {
		return 0, 0, 0, false
	}
	year := workspaceImportCSVInt(match[5])
	if len(match[5]) == 2 {
		year += 2000
	}
	return workspaceImportCSVInt(match[1]), workspaceImportCSVInt(match[3]), year, true
}

// workspaceImportCSVColumnCells are a column's cells, row by row.
func workspaceImportCSVColumnCells(rows [][]string, column int) []string {
	cells := make([]string, 0, len(rows))
	for _, row := range rows {
		if column < len(row) {
			cells = append(cells, row[column])
		}
	}
	return cells
}

// dayFirst is how a date column reads its days of two numbers, kept with the
// reading's notes when its cells left it unsettled.
func (reading *workspaceImportCSVReading) dayFirst(column string, cells []string, format string) bool {
	screen := reading != nil && reading.screenDayFirst
	dayFirst, note := workspaceImportCSVColumnDayOrder(column, cells, format, screen)
	if note != nil && reading != nil && reading.dayOrders != nil {
		*reading.dayOrders = append(*reading.dayOrders, *note)
	}
	return dayFirst
}

// workspaceImportDayOrderWarning says, in an import's answer, which date
// columns their cells didn't settle the order of, and how they were read.
func workspaceImportDayOrderWarning(notes []workspaceImportCSVDayOrderNote) string {
	if len(notes) == 0 {
		return ""
	}
	order := func(dayFirst bool) string {
		if dayFirst {
			return "day first"
		}
		return "month first"
	}
	said := make([]string, 0, len(notes))
	for _, note := range notes {
		if note.Mixed {
			said = append(said, fmt.Sprintf("%q holds dates written day first and others month first: each was read the one way it fits, and those that fit both %s.", note.Column, order(note.DayFirst)))
		} else {
			said = append(said, fmt.Sprintf("The dates in %q fit both day/month and month/day and were read %s.", note.Column, order(note.DayFirst)))
		}
	}
	return strings.Join(said, " ") + " A date property's format (day_month_year or month_day_year) reads such dates in its order."
}
