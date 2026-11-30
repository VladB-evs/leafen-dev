package app

import "strings"

// A "v2" pipe table is as wide as its header row, as Notion's "v2" reads one
// (seen 2026-11-30 through the public API's Markdown, written by
// replace_content and by update_content and read back as blocks): a row with
// more cells drops the ones past it ("| a | b | e |" under a header of two is
// "a" and "b", in a row update_content writes into a table too), one with
// fewer is filled with empty cells ("| a |" is "a" and ""), and a header row
// over a line marking another number of cells starts no table — its lines
// are text ("| a | b | c |⏎| --- | --- |" is a paragraph of those lines). A
// table written as its tags is as wide as its widest row
// (notionMarkdownTable), as Notion's is.

// notionMarkdownPipeTableColumns is how many columns the pipe table a line
// starts has, after the lines after it: its header row's cells when the
// line under it marks as many, else 0, as it starts none.
func notionMarkdownPipeTableColumns(trimmed string, after []string) int {
	if !strings.HasPrefix(trimmed, "|") || len(after) == 0 {
		return 0
	}
	marks := strings.TrimSpace(after[0])
	if !workspaceImportTableSeparatorPattern.MatchString(marks) {
		return 0
	}
	if columns := len(workspaceImportTableCells(trimmed)); len(workspaceImportTableCells(marks)) == columns {
		return columns
	}
	return 0
}

// notionMarkdownPipeTableRow is a pipe table row's cells, as many as its
// table has columns.
func notionMarkdownPipeTableRow(line string, columns int) []string {
	cells := workspaceImportTableCells(line)
	for len(cells) < columns {
		cells = append(cells, "")
	}
	return cells[:columns]
}
