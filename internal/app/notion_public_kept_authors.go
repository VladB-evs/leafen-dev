package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// Who made and last changed a page, a database page, a database and a block
// reads in the public API by one rule, the one their "Created by" and "Last
// edited by" read on the screen, in search, analytics, the MCP tools and
// people values: a Notion person or integration a migration kept by name,
// or a person a workspace move kept as a stand-in, where the move left them
// beside the person who brought them in (notion_imported_authors.go,
// notion_imported_block_authors.go) — the last editor only while the object
// is as the move left it — else the object's own record. Such a person reads
// by the ID they are kept by (notionPublicPersonID). (2026-12-03: a database
// page read by its kept maker, while the page it sat on and every block read
// by the person who moved them.) A comment keeps no one a move kept: a moved
// comment is its mover's, opening with its writer's name.

// notionPublicPersonID is the ID a person reads by in the public API: a
// person a move kept by the ID they are kept by, as their person value
// names them (notionDatabaseRowPagePeople), and anyone else by their
// Notion-compatible ID.
func notionPublicPersonID(internalID string) (string, error) {
	if validImportedPeopleSourceID(internalID) {
		return internalID, nil
	}
	return notionCompatibleUserID(internalID)
}

// notionPageKeptAuthors reads a page's maker and last editor by the rule.
func notionPageKeptAuthors(app core.App, page *core.Record) (string, string, error) {
	createdBy, lastEditedBy := page.GetString("created_by"), page.GetString("last_edited_by")
	kept, keptEdit, err := readNotionImportedAuthors(app, page.Id, page.GetString("updated"))
	if err != nil {
		return "", "", err
	}
	if kept != "" {
		createdBy = kept
	}
	if keptEdit != "" {
		lastEditedBy = keptEdit
	}
	return createdBy, lastEditedBy, nil
}

// notionBlockPublicAuthorIDs reads a block's public authors: its kept people
// by the rule, as its menu names them (pageBlockFirstMade, pageBlockLastEdits),
// or its connection's bot (connectionAuthorIDs).
func notionBlockPublicAuthorIDs(app core.App, block storedNotionBlock) (string, string, error) {
	createdBy, lastEditedBy := block.CreatedBy, block.LastEditedBy
	kept, err := importedBlockAuthorsOf(app, []string{block.ID})
	if err != nil {
		return "", "", err
	}
	if authors, found := kept[block.ID]; found {
		if authors.Created != "" {
			createdBy = authors.Created
		}
		lastEditedBy = authors.edit(pageBlockEdit{ActorID: lastEditedBy, At: block.Updated}).ActorID
	}
	return connectionAuthorIDs(
		app, connectionAuthoredBlock, block.ID, notionBlockEditMark(block.Updated), createdBy, lastEditedBy,
	)
}
