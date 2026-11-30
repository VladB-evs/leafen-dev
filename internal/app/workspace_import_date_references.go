package app

import "strings"

// An imported HTML document's <time datetime> is a date mention, as Notion's
// HTML import reads one (seen 2026-11-29, in a page its own HTML export wrote
// and in another): the web writes it as [words](leafen-date:<format>:<datetime>)
// (htmlImportDates.ts), its format "relative" where the <time> says
// data-notion-date-format="relative" and "full" otherwise. Read here, the
// mention is of the datetime's date — a day, or a time on the clock of the
// offset it was written with and on UTC's without one, as Notion's import
// and its Public API read a time (notionMentionDateKept) — with no end, time
// zone or time format, in that format; its words are "@" and the <time>'s
// (workspaceImportReferenceSpan). A datetime that is no date is no reference.

const workspaceImportDateReference = "leafen-date:"

// workspaceImportDateMention is the date mention a date reference names,
// written being what follows its scheme.
func workspaceImportDateMention(written string) (graphTextSpan, bool) {
	format, datetime, found := strings.Cut(written, ":")
	if !found || format != dateMentionFormatFull && format != dateMentionFormatRelative {
		return graphTextSpan{}, false
	}
	start, _, _ := notionMentionDateKept(strings.TrimSpace(datetime), "", "")
	if !validNotionMentionDateRange(start, "", "") {
		return graphTextSpan{}, false
	}
	return graphTextSpan{Mention: "date", Date: start, DateFormat: format}, true
}
