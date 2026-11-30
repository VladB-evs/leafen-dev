package app

import (
	"slices"
	"strings"
)

// table writes a plain table — a header row and nothing more — as a pipe
// table and any other as <table> with each cell's text on its own line, its
// columns' colors in <colgroup> and its rows' and cells' on <tr> and <td>.
func (w *notionMarkdownWriter) table(block workspaceExportMarkdownBlock, prefix string) ([]string, bool) {
	rows := [][]string{}
	rowColors, cellColors := []string{}, [][]string{}
	columnTags := notionMarkdownColumnTags(block.Content, prefix, false)
	fitted, _ := block.Content["fitPageWidth"].(bool)
	colored := len(columnTags) > 0 || fitted
	for _, row := range w.children[block.ID] {
		cells, written := notionMarkdownTableRowCells(row, w.mentions, "<br />")
		if !written {
			return nil, false
		}
		rows = append(rows, cells)
		color, _ := row.Content["color"].(string)
		cellColor := notionMarkdownStringList(row.Content["cellColors"])
		rowColors, cellColors = append(rowColors, color), append(cellColors, cellColor)
		colored = colored || color != "" || strings.Join(cellColor, "") != ""
	}
	columnHeader, _ := block.Content["hasColumnHeader"].(bool)
	rowHeader, _ := block.Content["hasRowHeader"].(bool)
	w.rendered = append(w.rendered, block.ID)
	for _, row := range w.children[block.ID] {
		w.visited[row.ID] = true
		w.rendered = append(w.rendered, row.ID)
	}
	if columnHeader && !rowHeader && !colored {
		// One without rows is an empty header cell, a row without cells none,
		// as Notion writes them (seen 2026-11-14: "|  |⏎| --- |", "|  |⏎|  |").
		if len(rows) == 0 {
			rows = [][]string{{""}}
		}
		lines := []string{}
		for index, cells := range rows {
			escaped := make([]string, len(cells))
			for column, cell := range cells {
				escaped[column] = notionMarkdownCellPipes(cell)
			}
			lines = append(lines, prefix+"| "+strings.Join(escaped, " | ")+" |")
			if index == 0 {
				lines = append(lines, prefix+"| "+strings.Join(slices.Repeat([]string{"---"}, len(cells)), " | ")+" |")
			}
		}
		return lines, true
	}
	opening := "<table"
	if fitted {
		opening += ` fit-page-width="true"`
	}
	if columnHeader {
		opening += ` header-row="true"`
	}
	if rowHeader {
		opening += ` header-column="true"`
	}
	lines := append([]string{prefix + opening + ">"}, columnTags...)
	for at, cells := range rows {
		row := notionMarkdownTableRowTags(prefix, rowColors[at], cells, cellColors[at])
		// Each row is a block of its own where it stands in a page's Markdown
		// (notion_page_markdown_block_marks.go).
		lines = append(lines, w.marked(w.children[block.ID][at].ID, graphBlockTypeTableRow, prefix, row)...)
	}
	return append(lines, prefix+"</table>"), true
}

// notionMarkdownTableRowTags writes a <table>'s row: its <tr> and a <td>
// for each cell with the cell's text on its own line, an empty cell closed
// at once, as Notion writes it (seen 2026-11-14).
func notionMarkdownTableRowTags(prefix, rowColor string, cells, cellColors []string) []string {
	row := []string{prefix + "<tr" + notionMarkdownColorAttribute(rowColor) + ">"}
	for column, cell := range cells {
		color := ""
		if column < len(cellColors) {
			color = cellColors[column]
		}
		if opening := prefix + "<td" + notionMarkdownColorAttribute(color) + ">"; cell == "" {
			row = append(row, opening+"</td>")
		} else {
			row = append(row, opening, prefix+cell, prefix+"</td>")
		}
	}
	return append(row, prefix+"</tr>")
}

// notionMarkdownTableRowAlone writes a table's row without its table, as
// the row stands in it; false for another block or a row whose cells
// don't write.
func notionMarkdownTableRowAlone(row workspaceExportMarkdownBlock, mentions notionMarkdownMentions) (string, bool) {
	cells, written := notionMarkdownTableRowCells(row, mentions, "<br />")
	if !written {
		return "", false
	}
	color, _ := row.Content["color"].(string)
	return strings.Join(notionMarkdownTableRowTags("", color, cells, notionMarkdownStringList(row.Content["cellColors"])), "\n"), true
}
