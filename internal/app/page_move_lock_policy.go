package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// pageMoveLockConflict is the sole server-side policy owner for movement out
// of a locked parent or into a locked destination page, in the app: a lock
// holds the move only for one it stops (pageLockedFor), so one who unlocked
// the page for themselves moves its pages out and pages into it, as Notion's
// "옮기기" does then (seen 2026-11-30 in Chrome: a page under a locked page
// had no "옮기기" until its parent was unlocked for the reader alone, and the
// move window then listed the parent and moved pages into it). The public
// API and MCP move by access alone (pageLockIgnored), as Notion's API does.
// The caller supplies the already-authorized destination so same-parent moves
// add no duplicate read; none for a move into a database, which only its
// source's lock holds (database_move_lock.go).
func pageMoveLockConflict(app core.App, principalID string, authorization pageAuthorization, destination *core.Record) (bool, error) {
	if locked, err := pageLockedFor(app, destination, principalID); err != nil || locked {
		return locked, err
	}
	currentParentID := authorization.Page.GetString("parent_id")
	if currentParentID == "" || destination != nil && currentParentID == destination.Id {
		return false, nil
	}
	currentParent, err := app.FindRecordById(pagesCollection, currentParentID)
	if err != nil {
		return false, err
	}
	if currentParent.GetString("workspace") != authorization.Workspace.WorkspaceID ||
		currentParent.GetString("owner") != authorization.Workspace.OwnerID {
		return true, nil
	}
	return pageLockedFor(app, currentParent, principalID)
}
