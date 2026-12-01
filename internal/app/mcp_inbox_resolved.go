package app

import (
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
// all its threads are (comment_page_discussion.go), as get-comments says.
func mcpInboxNoticesResolved(app core.App, notices []mcpInboxNotice) {
	ids := make([]any, 0, len(notices))
	for _, notice := range notices {
		if notice.CommentID != "" {
			ids = append(ids, notice.CommentID)
		}
	}
	if len(ids) == 0 {
		return
	}
	rows := []struct {
		ID          string `db:"id"`
		WorkspaceID string `db:"workspace_id"`
	}{}
	// dropped read: a notice's mark only; unread, the notice goes without it, as before
	if err := app.DB().Select("comment.id", "comment.workspace_id").
		From(commentsTable+" comment").
		InnerJoin(commentsTable+" root", dbx.NewExp(
			"[[root.id]] = CASE WHEN [[comment.parent_id]] = '' THEN [[comment.id]] ELSE [[comment.parent_id]] END")).
		Where(dbx.HashExp{"root.resolved": 1}).
		AndWhere(dbx.NewExp("NOT (" + commentOnPageItselfSQL("[[root]]") + " AND " + pageDiscussionOpenSQL("[[root]]") + ")")).
		AndWhere(dbx.In("comment.id", ids...)).
		All(&rows); err != nil {
		return
	}
	resolved := make(map[[2]string]bool, len(rows))
	for _, row := range rows {
		resolved[[2]string{row.WorkspaceID, row.ID}] = true
	}
	for index := range notices {
		notices[index].Resolved = resolved[[2]string{notices[index].WorkspaceID, notices[index].CommentID}]
	}
}
