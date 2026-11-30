package app

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A creating call whose one change was made, and that then failed at a step
// after it — a database's taking into the wiki its page is in, a comment's
// marking the text it is on, a database page's copy with its sub-items more
// than one change takes — answered only with the failure, and an agent that
// sent it again made a second database, comment or copy; cut by the
// server's stop it was told 503, its answer lost. Its answer says what was
// made and where, why it stopped, and not to send the call again, as a
// create-pages call made in part says which pages it made
// (mcp_page_create_partial.go); cut by the stop it is answered so, 200
// (mcp_answer_kept.go).

const errorCodeMCPMadeUnfinished = "LEAFEN_MCP_MADE_UNFINISHED"

// mcpMadeUnfinished is cause as the answer of a call of tool that made made,
// found at address and read with reader, before cause stopped it; nil
// without a cause.
func mcpMadeUnfinished(app core.App, tool, made, address, reader string, cause error) error {
	if cause == nil {
		return nil
	}
	why := mcpMadePartWhy(app, cause, "leafen mcp made, then failed", "tool", tool)
	return &mcpPagesPartlyMade{text: fmt.Sprintf(
		"%s: %s was made, %s, before %s, and the call couldn't finish. Read it with %s rather than send the call again: the call as it was makes another.",
		errorCodeMCPMadeUnfinished, made, address, why, reader,
	)}
}

// mcpDatabaseMadeUnfinished is the answer of a notion-create-database call
// whose database, on pageID, was made before err stopped it.
func mcpDatabaseMadeUnfinished(app core.App, authority mcpAuthority, pageID string, err error) error {
	return mcpMadeUnfinished(app, "notion-create-database", "the database", mcpPageAddress(app, authority, pageID), "notion-fetch", mcpDatabaseCreateError(err))
}

// mcpCommentMadeUnfinished is the answer of a notion-create-comment call
// whose comment was made before err stopped it marking the text it is on.
func mcpCommentMadeUnfinished(app core.App, comment commentRecord, err error) error {
	return mcpMadeUnfinished(app, "notion-create-comment", "the comment", "ID "+mcpCommentID(app, comment.WorkspaceID, comment.ID),
		"notion-get-comments", mcpCommentError(err))
}

// mcpRowCopyMadeUnfinished is the answer of a notion-duplicate-page call of
// a database page whose copy, copyID, was made before err stopped it copying
// the rest of its sub-items; err as it is when no copy was made.
func mcpRowCopyMadeUnfinished(app core.App, authority mcpAuthority, copyID string, err error) error {
	// dropped read: the call's own failure only; unread, it answers as it did before a copy was looked for
	if _, found := app.FindRecordById(pagesCollection, copyID); found != nil {
		return err
	}
	return mcpMadeUnfinished(app, "notion-duplicate-page", "a copy of the page short of some of its sub-items",
		mcpPageURL(authority, copyID), "notion-fetch", err)
}
