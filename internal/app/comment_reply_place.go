package app

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A thread stands on one place: its first comment's block, or the page
// itself. A reply stands where its thread's first comment stands, whatever
// block it was sent with (validateCommentAnchor), as the editor sends one;
// a workspace moved in from another server keeps its replies so too
// (validateWorkspaceImportCommentChunk). Everything that reads a comment's
// place goes by it: the public API's parent and discussion, a block's list
// of comments, the page's own discussion, a block made a page taking its
// comments along (2026-12-01: replies a Notion move wrote without their
// thread's block read through the public API as the page's own comments,
// in the page's own discussion, and were missing from their block's list).

// keepRepliesWithTheirThreads puts each reply that stands elsewhere than its
// thread's first comment — those a Notion move wrote without its block —
// where its first comment stands.
func keepRepliesWithTheirThreads(app core.App) error {
	_, err := app.DB().NewQuery(`
		UPDATE {{leafen_comments}} SET [[block_id]] = (
			SELECT [[root]].[[block_id]] FROM {{leafen_comments}} [[root]]
			WHERE [[root]].[[id]] = {{leafen_comments}}.[[parent_id]])
		WHERE [[parent_id]] != '' AND EXISTS (
			SELECT 1 FROM {{leafen_comments}} [[root]]
			WHERE [[root]].[[id]] = {{leafen_comments}}.[[parent_id]]
				AND [[root]].[[block_id]] != {{leafen_comments}}.[[block_id]])
	`).Execute()
	return err
}

// validateRepliesWithTheirThreads is its check: the table it reads and
// writes is there.
func validateRepliesWithTheirThreads(app core.App) error {
	if !app.HasTable("leafen_comments") {
		return fmt.Errorf("replies with their threads: the table leafen_comments is missing")
	}
	return nil
}
