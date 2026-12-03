package app

import (
	"slices"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// pageBlockClearedSpan is a block's empty text span that begins its history
// or follows a gap, with the version it begins at.
type pageBlockClearedSpan struct {
	BlockID      string `db:"block_id"`
	Cursor       int    `db:"valid_from"`
	ActorID      string `db:"actor_id"`
	CreatedAt    int64  `db:"created_at"`
	Connection   string `db:"connection_name"`
	ConnectionID string `db:"connection_id"`
}

// pageBlockClearedEdits are the edits of blocks whose text someone emptied
// before the page's next history checkpoint gave them their first span. Such
// a span is empty as a block without text's is — a divider's, a sub-page's —
// and only text spans that hold text edit a block where none came before
// (pageBlockLastEdits), so a line made with text and cleared before that
// checkpoint named who made it, not who cleared it. The checkpoint gives a
// block typed in since the one before its span from its last typing's version
// (settlePageHistoryTextSpans), and that version's typing names the block; a
// block without text is typed in by no version, its span starting wherever
// the checkpoint fell. So an empty first span edits its block when its own
// version typed in that block. `in` and `params` name the blocks asked about
// as the spans' query does.
func pageBlockClearedEdits(app core.App, pageID, in string, params dbx.Params) ([]pageBlockClearedSpan, error) {
	spans := []pageBlockClearedSpan{}
	if err := app.DB().NewQuery(`
		SELECT [[span]].[[block_id]], [[span]].[[valid_from]], [[version]].[[actor_id]], [[version]].[[created_at]],
			[[version]].[[connection_name]], [[version]].[[connection_id]]
		FROM (
			SELECT [[block_id]], [[valid_from]], [[plain_text]], [[rich_text]],
				LAG([[valid_through]]) OVER (PARTITION BY [[block_id]] ORDER BY [[valid_from]]) AS [[before_through]]
			FROM {{leafen_page_history_text_spans}}
			WHERE [[page_id]] = {:pageId} AND [[block_id]] IN (` + in + `)
		) [[span]]
		JOIN {{leafen_page_history_versions}} [[version]]
			ON [[version]].[[page_id]] = {:pageId} AND [[version]].[[version_cursor]] = [[span]].[[valid_from]]
		WHERE ([[span]].[[before_through]] IS NULL OR [[span]].[[before_through]] != [[span]].[[valid_from]] - 1)
			AND COALESCE([[span]].[[plain_text]], '') = '' AND COALESCE([[span]].[[rich_text]], '') IN ('', '[]', 'null')
			AND ([[version]].[[source]] != {:baseline}
				OR [[version]].[[version_cursor]] = 0 AND [[version]].[[created_at]] <= {:madeUntil})
			AND ` + pageHistoryEditVersion("version") + `
	`).Bind(params).All(&spans); err != nil || len(spans) == 0 {
		return nil, err
	}
	cursors := []string{}
	for _, span := range spans {
		if cursor := strconv.Itoa(span.Cursor); !slices.Contains(cursors, cursor) {
			cursors = append(cursors, cursor)
		}
	}
	events := []struct {
		Cursor  int    `db:"version_cursor"`
		Payload []byte `db:"payload"`
	}{}
	if err := app.DB().NewQuery(`
		SELECT [[version_cursor]], [[payload]] FROM {{leafen_page_history_events}}
		WHERE [[page_id]] = {:pageId} AND [[kind]] = {:kind} AND [[version_cursor]] IN (` + strings.Join(cursors, ", ") + `)
	`).Bind(dbx.Params{"pageId": pageID, "kind": pageHistoryEventCollaboration}).All(&events); err != nil {
		return nil, err
	}
	typed := map[int][]string{}
	for _, event := range events {
		envelope, err := pageHistoryEventPayload(event.Payload)
		if err != nil {
			return nil, err
		}
		for _, delta := range envelope.TextDeltas {
			typed[event.Cursor] = append(typed[event.Cursor], delta.BlockID)
		}
	}
	cleared := spans[:0]
	for _, span := range spans {
		if slices.Contains(typed[span.Cursor], span.BlockID) {
			cleared = append(cleared, span)
		}
	}
	return cleared, nil
}
