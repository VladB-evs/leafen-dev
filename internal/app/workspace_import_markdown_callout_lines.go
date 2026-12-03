package app

import (
	"strings"
	"unicode"
)

// How an import's Markdown reads a callout's lines: whether its first line is
// a block of its own or colored text, and which lines after its tag are its
// text (split from workspace_import_parser.go).

// notionMarkdownCalloutBlockLine reports whether a callout's first line is
// a block of its own rather than text: a heading, a list item, a to-do, a
// quote, a divider, a colored line, media, a table or a tag's block.
func notionMarkdownCalloutBlockLine(lines []string, index int, indentOf func(string) int, options markdownParseOptions) bool {
	line := strings.TrimRightFunc(lines[index], unicode.IsSpace)
	if _, color := takeNotionMarkdownBlockColor(line); color != "" {
		return true
	}
	if _, _, _, _, matched := classifyWorkspaceImportMarkdownLine(line, options.KeepLineEnds); matched {
		return true
	}
	if _, _, media := workspaceImportMediaLine(lines[index]); media {
		return true
	}
	if _, used, _ := workspaceImportTable(lines, index); used > 0 {
		return true
	}
	_, used, _ := notionMarkdownStructure(lines, index, indentOf, options.KeepLineEnds, options.SitePages)
	return used > 0
}

// notionMarkdownCalloutColoredLine reports whether a callout's first line is
// a paragraph of text, or an empty one, in a color.
func notionMarkdownCalloutColoredLine(line string, options markdownParseOptions) bool {
	rest, color := takeNotionMarkdownBlockColor(strings.TrimRightFunc(line, unicode.IsSpace))
	if color == "" {
		return false
	}
	if _, _, _, _, matched := classifyWorkspaceImportMarkdownLine(rest, options.KeepLineEnds); matched {
		return false
	}
	_, _, media := workspaceImportMediaLine(rest)
	return !media
}

// notionMarkdownCalloutText reports whether a line after a callout's tag is
// its text: one level in, and not a block's own tag.
func notionMarkdownCalloutText(line string, indent int, options markdownParseOptions) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || notionMarkdownIndent(line) != indent+1 || trimmed == notionMarkdownCalloutClose ||
		strings.EqualFold(trimmed, "<empty-block/>") || strings.HasPrefix(trimmed, "```") {
		return false
	}
	if _, _, _, callout := notionMarkdownCalloutLine(trimmed); callout {
		return false
	}
	if options.Reference != nil {
		if _, _, reference := options.Reference(line); reference {
			return false
		}
	}
	return true
}
