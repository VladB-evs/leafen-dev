package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// An organization's security settings may keep its workspaces' pages in
// them: "다른 워크스페이스로 페이지 복제 비활성화" refuses moving a page to
// another workspace and duplicating one there alike
// (enforceSharingSecurityCrossWorkspaceCopy). Each workspace the bootstrap
// lists says so (pagesStayIn), so "옮기기" shows the other workspaces dimmed
// with the reason before one is chosen, not after (2026-12-02: the picker
// offered them, its note said a page could be moved or duplicated there, and
// the choice was refused in the organization's words).

// workspacePagesStayIn reads, an organization at a time, whether its
// workspaces keep their pages in them; a failed read keeps them open, where
// the move or copy is refused as before.
func workspacePagesStayIn(app core.App) func(organizationID string) bool {
	read := map[string]bool{}
	return func(organizationID string) bool {
		if stays, known := read[organizationID]; known {
			return stays
		}
		source := workspaceAuthorization{WorkspaceID: organizationID + ":source", Organization: organizationAuthorization{OrganizationID: organizationID}}
		err := enforceSharingSecurityCrossWorkspaceCopy(app, source, workspaceAuthorization{WorkspaceID: organizationID + ":other"})
		read[organizationID] = errors.Is(err, errOrganizationSharingSecurityBlocked)
		return read[organizationID]
	}
}
