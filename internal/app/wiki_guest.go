package app

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A guest turns a page into a wiki, or a wiki back into a page, only with
// the page's full access, as Notion's guest does (seen 2026-11-28 in Chrome,
// two tabs at different times: a guest given full access had "더 보기 ›
// 위키로 전환", which made the wiki, and its "위키 전환 취소" undid it; one
// given edit has no such row). The page menu reads the same rule
// (pageReaderChrome.ts's pageMenuGuestRows); the workspace's own people keep
// theirs: whoever edits the page.

// refuseGuestWikiChange refuses a guest's wiki change of a page they don't
// have full access to.
func refuseGuestWikiChange(app core.App, actorID string, authorization pageAuthorization) error {
	if authorization.AccessRole >= pageAccessRoleFullAccess {
		return nil
	}
	guest, err := workspaceGuest(app, actorID, authorization.Workspace.WorkspaceID)
	if err != nil || !guest {
		return err
	}
	return permissionDenied()
}

// authorizeWikiActor is whether the person who asked a wiki change still may
// follow it (change false) or carry it on (change true): the workspace's
// people as before, by the workspace, and a guest by their full access to
// the change's page.
func authorizeWikiActor(app core.App, actorID string, job storedWikiMutation, change bool) error {
	if change {
		_, err := wikiActorWorkspace(app, actorID, job.WorkspaceID, job.TargetPageID)
		return err
	}
	_, err := authorizeWorkspace(app, actorID, job.WorkspaceID, permissionWorkspaceRead)
	if !isPermissionDenied(err) {
		return err
	}
	_, guestErr := wikiActorWorkspace(app, actorID, job.WorkspaceID, job.TargetPageID)
	return guestErr
}

// wikiActorWorkspace is the workspace as a wiki change of the page writes in
// it for its asker: theirs to write in, or, for a guest with the page's full
// access, as the page gives it to them (authorizePage). The change holds its
// page from everyone while it runs (page_access_hold.go), its asker too.
func wikiActorWorkspace(app core.App, actorID, workspaceID, pageID string) (workspaceAuthorization, error) {
	workspace, err := authorizeWorkspace(app, actorID, workspaceID, permissionWorkspaceWrite)
	if !isPermissionDenied(err) {
		return workspace, err
	}
	authorization, pageErr := pageAccessDespiteHold(authorizePage(app, actorID, pageID, permissionWorkspaceRead))
	if pageErr != nil {
		return workspaceAuthorization{}, pageErr
	}
	if authorization.AccessRole < pageAccessRoleFullAccess || authorization.Workspace.WorkspaceID != workspaceID {
		return workspaceAuthorization{}, err
	}
	return authorization.Workspace, nil
}
