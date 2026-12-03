package app

import (
	"encoding/json"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// mcpInboxNoticesResolved marks the notices whose comment's discussion is
// resolved now, as the app's inbox row says under them
// (markResolvedNotificationThreads): notion-get-comments lists such a
// discussion with include_resolved or by its discussion_id, and an agent
// that looked for one among the open ones found nothing and no word of why
// (2026-11-29). A reply's discussion is its thread's root; a comment left
// on the page itself is in the page's own discussion, resolved only once
// all its threads are (comment_page_discussion.go), as get-comments says —
// asked once for each page the notices name.
func mcpInboxNoticesResolved(app core.App, notices []mcpInboxNotice) {
	ids := make([]string, 0, len(notices))
	for _, notice := range notices {
		if notice.CommentID != "" {
			ids = append(ids, notice.CommentID)
		}
	}
	if len(ids) == 0 {
		return
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return
	}
	rows := []struct {
		ID          string `db:"id"`
		WorkspaceID string `db:"workspace_id"`
		TargetKind  string `db:"target_kind"`
		TargetID    string `db:"target_id"`
		OnPage      int    `db:"on_page"`
	}{}
	// dropped read: a notice's mark only; unread, the notice goes without it, as before
	if err := app.DB().NewQuery(`
		SELECT [[comment]].[[id]], [[comment]].[[workspace_id]], [[root]].[[target_kind]], [[root]].[[target_id]],
			(` + commentOnPageItselfSQL("[[root]]") + `) AS [[on_page]]
		FROM {{` + commentsTable + `}} [[comment]]
		JOIN {{` + commentsTable + `}} [[root]]
			ON [[root]].[[id]] = CASE WHEN [[comment]].[[parent_id]] = '' THEN [[comment]].[[id]] ELSE [[comment]].[[parent_id]] END
		WHERE [[root]].[[resolved]] = 1 AND [[comment]].[[id]] IN (SELECT [[value]] FROM json_each({:ids}))
	`).Bind(dbx.Params{"ids": string(encoded)}).All(&rows); err != nil {
		return
	}
	open := map[[3]string]bool{}
	resolved := make(map[[2]string]bool, len(rows))
	for _, row := range rows {
		if row.OnPage != 0 {
			page := [3]string{row.WorkspaceID, row.TargetKind, row.TargetID}
			if _, asked := open[page]; !asked {
				// dropped read: as above
				if open[page], err = pageDiscussionOpen(app, row.WorkspaceID, row.TargetKind, row.TargetID); err != nil {
					return
				}
			}
			if open[page] {
				continue
			}
		}
		resolved[[2]string{row.WorkspaceID, row.ID}] = true
	}
	for index := range notices {
		notices[index].Resolved = resolved[[2]string{notices[index].WorkspaceID, notices[index].CommentID}]
	}
}
