package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// assertContentGraphFences holds a change to the body revision and the page
// cursor it was read at. A change kept on a device and sent as its page goes
// — a database the page starts as — had no time to read them first: sent as
// the page is held (asHeld), it is held to neither, as one read just before
// would be; the empty lines it takes away are still checked under the room's
// lock (keepDatabaseStartWriting).
//
// A change of the page's body planned on the body as its own read gave it
// (rowsPass) isn't held back by changes saved since that only changed the
// rows of the page's databases, which its body doesn't hold: people editing
// an inline database's rows moved the page's revision under an agent's
// Markdown change of the page's text again and again, and each of its five
// plans lost to one, on a page of a 60-row table under a NAS-class server
// (2026-12-03: eight of eight update_content calls refused). A change of the
// page's blocks still holds it back.
func assertContentGraphFences(app core.App, ownerID, pageID string, page *core.Record, input graphMutationInput, rowsPass bool) error {
	if input.AsHeld {
		return nil
	}
	if err := assertContentGraphRevision(app, ownerID, pageID, input.BaseGraphRevision); err != nil &&
		!(rowsPass && pageMarkdownMovedUnder(err) && graphChangedOnlyRowsSince(app, ownerID, pageID, *input.BaseGraphRevision)) {
		return err
	}
	return assertContentGraphPageCursor(page, input.BasePageCursor)
}

// graphChangedOnlyRowsSince says every change of the page saved after the
// revision `since` changed only rows of its databases, each saying so.
func graphChangedOnlyRowsSince(app core.App, ownerID, pageID string, since int) bool {
	parts, count, said, err := graphPageChangesParts(app, ownerID, pageID, since)
	// dropped read: unread, the change is held back as before, its plan made again
	return err == nil && said && count > 0 && count <= maxGraphChangedRows && len(parts.OnlyRows) > 0 && !parts.Databases && !parts.PageBlocks
}
