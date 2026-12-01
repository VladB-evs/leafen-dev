package app

import (
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A move's words name where it comes from: Notion, or, for another tool's
// bundle (notion_bundle_sources.go), that tool as its source is named — in
// the import window, the report, the check against the source and the inbox
// alike. A person moving their Markdown notes in never reads that something
// came from Notion, or was checked against it.

// moveSourceWords is a move's words for its source: as they are for a move
// from Notion, and for a bundle's with the tool's name where they say Notion.
func moveSourceWords(words map[string]string, tool string) map[string]string {
	if strings.TrimSpace(tool) == "" {
		return words
	}
	named := make(map[string]string, len(words))
	for key, value := range words {
		named[key] = moveSourceSentence(value, tool)
	}
	return named
}

// moveSourceSentence is one line of a move's words for its source, by the
// same rule as moveSourceWords. A Korean "Notion이 …" (what Notion gives or
// doesn't) becomes what the tool's export gives.
func moveSourceSentence(value, tool string) string {
	if strings.TrimSpace(tool) == "" {
		return value
	}
	return strings.ReplaceAll(strings.ReplaceAll(value, "Notion이 ", tool+" 내보내기가 "), "Notion", tool)
}

// moveSourceTool is the tool a migration moves a bundle from, as its source
// is named, or "" for a move from Notion (and on a failed read, which leaves
// the words as they are).
func moveSourceTool(app core.App, migrationID string) string {
	tool := ""
	// dropped read: words only; unread, the words name Notion
	_ = app.DB().NewQuery(`
		SELECT COALESCE((SELECT [[bundle]].[[label]] FROM {{leafen_bundle_import_sources}} AS [[bundle]]
			WHERE [[bundle]].[[connection_id]] = [[migration]].[[connection_id]]), '')
		FROM {{leafen_notion_migrations}} AS [[migration]] WHERE [[migration]].[[id]] = {:id}
	`).Bind(dbx.Params{"id": migrationID}).Row(&tool)
	return strings.TrimSpace(tool)
}
