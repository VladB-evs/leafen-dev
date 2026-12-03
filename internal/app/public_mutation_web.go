package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A page's web link, as its share window's web sharing keeps it: its key is
// kept sealed (administrator_settings_crypto.go) and found by its digest.

type storedPublicMutationShareLink struct {
	ID             string `db:"id"`
	WorkspaceID    string `db:"workspace_id"`
	RootPageID     string `db:"root_page_id"`
	TokenCipher    string `db:"token_cipher"`
	Enabled        bool   `db:"enabled"`
	WebEnabled     bool   `db:"web_enabled"`
	ExpiresAt      string `db:"expires_at"`
	SourceRevision int    `db:"source_revision"`
	Role           string `db:"role"`
}

func loadPublicMutationShareLink(
	app core.App, id, workspaceID, pageID string,
) (storedPublicMutationShareLink, error) {
	row := storedPublicMutationShareLink{}
	err := app.DB().NewQuery(`
		SELECT [[id]],[[workspace_id]],[[root_page_id]],[[token_cipher]],[[enabled]],[[web_enabled]],[[expires_at]],
			[[source_revision]],[[role]]
		FROM {{leafen_public_share_links}}
		WHERE [[id]]={:id} AND [[workspace_id]]={:workspaceId} AND [[root_page_id]]={:pageId}
	`).Bind(dbx.Params{"id": id, "workspaceId": workspaceID, "pageId": pageID}).One(&row)
	return row, err
}
