package app

import (
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// What may go to the top of a person's private pages beyond what page
// creation and moves read: an import, and a move of their own pages there.

// privateTopClosed is whether the organization keeps the person, a
// restricted member of the workspace, from making private pages
// (restrictedPrivatePagesRefused).
func privateTopClosed(app core.App, principalID, workspaceID string) (bool, error) {
	authorization, err := authorizeWorkspace(app, principalID, workspaceID, permissionWorkspaceWrite)
	if err != nil {
		return false, err
	}
	return restrictedPrivatePagesRefused(app, authorization)
}

// refuseImportToClosedPrivatePages refuses an import with no place named, which
// would make private pages, to a person who may make none
// (privateTopClosed).
func refuseImportToClosedPrivatePages(app core.App, principalID, workspaceID string, input workspaceImportInput) error {
	if input.ParentPageID != "" || input.TeamspaceID != "" || input.DataSourceID != "" {
		return nil
	}
	closed, err := privateTopClosed(app, principalID, workspaceID)
	if err != nil || !closed {
		return err
	}
	return refusedFor(http.StatusForbidden, errorCodePermissionDenied, "Check parentPageId: the organization keeps its restricted "+
		"members from making private pages, which an import with no place would make; name a teamspace (teamspaceId), a page "+
		"(parentPageId) or a database (dataSourceId) for it.", apiErrorField{Name: "parentPageId", Problem: "required here"})
}

// refuseImportPageToClosedPrivatePages refuses to put an import's page at the
// top of private pages for a person kept from making them (privateTopClosed)
// — one whose asked place can no longer hold it, or a page a Leafen archive
// keeps private: it has no place left, and an import with none is refused.
func refuseImportPageToClosedPrivatePages(app core.App, principalID, workspaceID string) error {
	closed, err := privateTopClosed(app, principalID, workspaceID)
	if err != nil || !closed {
		return err
	}
	return permissionDenied()
}

// guestKeepsOwnPrivatePage is whether the actor, not a member of the
// workspace, is one waiting to be a member who moves the page, already in
// their private pages, to the top of them (pending_guest_private_pages.go):
// they move none into them from elsewhere.
func guestKeepsOwnPrivatePage(app core.App, actorID string, authorization pageAuthorization) (bool, error) {
	place := pagePlaceOf(authorization.Page)
	if place.TeamspaceID != "" || place.PrivateOwnerID != actorID {
		return false, nil
	}
	workspace, err := app.FindRecordById(workspacesCollection, authorization.Workspace.WorkspaceID)
	if err != nil {
		return false, err
	}
	return pendingGuestPrivatePages(app, actorID, workspace)
}
