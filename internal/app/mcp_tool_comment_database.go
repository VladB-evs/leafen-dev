package app

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A database has no discussions of its own, in Leafen's app and in Notion
// (a database's page has no comments in its bar): its pages do, each a
// page's comments. notion-get-comments and notion-create-comment named a
// database — its address, its page, or one of its data sources — as an item
// that "can't be commented on, or is gone", and an agent took a database it
// had just made for deleted (2026-11-29). They say instead what a database
// is and where its comments go, to an account that can read the database;
// anyone else is told what they were told before, which says nothing of it.

const mcpCommentDatabaseRefusal = "that is a database, which has no comments of its own: its pages take them, each by its own page_id " +
	"(notion-query-data-sources lists them)"

// mcpCommentRefusal is what a comment tool says of the ID written where a
// page's or a database page's is asked for, which it couldn't comment on.
func mcpCommentRefusal(app core.App, authority mcpAuthority, written string) error {
	if mcpCommentNamesDatabase(app, authority, written) {
		return mcpInvalid("%s", mcpCommentDatabaseRefusal)
	}
	return mcpDenied("this account can't comment on that item, or it is gone")
}

// mcpCommentNamesDatabase says whether what was written names a database or
// one of its data sources that the account reads, as notion-fetch reads it.
func mcpCommentNamesDatabase(app core.App, authority mcpAuthority, written string) bool {
	written = strings.TrimSpace(written)
	pageID := ""
	if dataSourceID, ok := parseMCPDataSourceURL(mcpLocalID(app, written)); ok {
		// dropped read: names a refusal's reason only; unread, the refusal stays as it was
		if location, err := loadMCPDataSourceLocationToRead(app, dataSourceID); err == nil {
			pageID = location.PageID
		}
	} else if databaseID, ok := resolveMCPDatabaseID(app, written); ok {
		// dropped read: names a refusal's reason only; unread, the refusal stays as it was
		if location, err := loadMCPDatabaseContainerLocationWith(app, databaseID, true); err == nil {
			pageID = location.PageID
		}
	}
	if pageID == "" {
		return false
	}
	_, err := authorizePage(app, authority.PrincipalID, pageID, permissionWorkspaceRead)
	// dropped read: names a refusal's reason only; unread, the refusal stays as it was
	return err == nil && mcpAuthorityReachesPageID(app, authority, pageID)
}
