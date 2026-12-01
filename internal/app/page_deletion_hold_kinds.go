package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The 30 days after a deletion for good (page_deletion_hold.go) keep a page,
// a database item's trash event, a deleted template of a database
// (database_template_hold.go) and a database deleted for good from the trash
// (database_deletion_hold.go) alike: one hold each, under the ID the trash
// names it by, its pages behind the hold's fence and out of everyone's sight,
// one line of the workspace owner's list to bring back or delete at once, and
// away when the days are up. What a hold keeps decides how it comes back and
// how it goes, which only these few places ask.

// deletionHoldKind is what a hold keeps, as the owner's list names it.
type deletionHoldKind string

const (
	deletionHoldPage     deletionHoldKind = deletedPageKindPage
	deletionHoldRow      deletionHoldKind = deletedPageKindRow
	deletionHoldTemplate deletionHoldKind = deletedPageKindTemplate
	deletionHoldDatabase deletionHoldKind = deletedPageKindDatabase
)

// deletionHeldSQL says a hold of the 30 days keeps the ID the expression
// names: a page, a row's trash event, a template or a database the trash
// names so.
func deletionHeldSQL(id string) string {
	return `EXISTS (SELECT 1 FROM {{leafen_page_deletion_holds}} AS [[held_key]] WHERE [[held_key]].[[page_id]] = ` + id + `)`
}

// deletionHoldKindSQL names what the hold whose ID the expression names
// keeps, its page record (if any) aliased by page.
func deletionHoldKindSQL(id, page string) string {
	return `(CASE WHEN EXISTS (SELECT 1 FROM {{leafen_database_templates}} AS [[held_template]]
			WHERE [[held_template]].[[id]] = ` + id + `) THEN '` + string(deletionHoldTemplate) + `'
		WHEN ` + page + `.[[id]] IS NULL THEN '` + string(deletionHoldDatabase) + `'
		WHEN ` + page + `.[[data_source_id]] != '' THEN '` + string(deletionHoldRow) + `'
		ELSE '` + string(deletionHoldPage) + `' END)`
}

// deletionHoldJudgedPageSQL names the page the hold whose ID the expression
// names is judged by — who reads it, and whether a legal hold keeps it: a
// page or a row by itself, a template or a database by the page holding its
// database, as the trash judges them.
func deletionHoldJudgedPageSQL(id string) string {
	return `COALESCE(
		(SELECT [[judged_template]].[[page_id]] FROM {{leafen_database_templates}} AS [[judged_template]]
			WHERE [[judged_template]].[[id]] = ` + id + `),
		(SELECT [[judged_database]].[[page_id]] FROM {{leafen_deleted_databases}} AS [[judged_database]]
			WHERE [[judged_database]].[[block_id]] = ` + id + `),
		(SELECT [[judged_tombstone]].[[page_id]] FROM {{leafen_block_trash_tombstones}} AS [[judged_tombstone]]
			WHERE [[judged_tombstone]].[[root_block_id]] = ` + id + ` AND EXISTS (
				SELECT 1 FROM {{leafen_database_container_trash}} AS [[judged_container]]
				WHERE [[judged_container]].[[root_block_id]] = ` + id + ` AND [[judged_container]].[[kind]] = 'source')),
		(SELECT [[judged_kept]].[[page_id]] FROM {{leafen_data_source_trash_in_place}} AS [[judged_kept]]
			WHERE [[judged_kept]].[[data_source_id]] = ` + id + `),
		` + id + `)`
}

// loadDeletionHoldKind says what the hold of the ID keeps.
func loadDeletionHoldKind(app core.App, id string) (deletionHoldKind, error) {
	if row, err := heldRowTrashEvent(app, id); err != nil || row {
		return deletionHoldRow, err
	}
	var kind string
	err := app.DB().NewQuery(`
		SELECT ` + deletionHoldKindSQL("{:id}", "[[page]]") + ` FROM (SELECT 1) AS [[one]]
		LEFT JOIN {{leafen_pages}} AS [[page]] ON [[page]].[[id]] = {:id}
	`).Bind(dbx.Params{"id": id}).Row(&kind)
	return deletionHoldKind(kind), err
}

// deletionHoldJudgedPage is the page the hold of the ID is judged by.
func deletionHoldJudgedPage(app core.App, id string) (string, error) {
	var pageID string
	err := app.DB().NewQuery(`SELECT ` + deletionHoldJudgedPageSQL("{:id}")).Bind(dbx.Params{"id": id}).Row(&pageID)
	return pageID, err
}

// recoverHeldKind puts a held template or database back in the trash, for
// its own 30 days there, as recoverDeletedPage does a page or a row; false
// for a page or a row, which it leaves to that.
func recoverHeldKind(app core.App, workspaceID, id string) (bool, error) {
	kind, err := loadDeletionHoldKind(app, id)
	if err != nil {
		return false, err
	}
	switch kind {
	case deletionHoldTemplate:
		return true, recoverHeldDatabaseTemplate(app, workspaceID, id)
	case deletionHoldDatabase:
		return true, recoverHeldTrashedDatabase(app, workspaceID, id)
	}
	return false, nil
}

// endHeldKindAndDelete ends a held template's or database's 30 days and
// deletes it, its pages going from the hold's fence to their deletion with
// no moment between; false for a page or a row, which it leaves to
// endDeletionHoldAndDelete.
func endHeldKindAndDelete(app core.App, workspaceID, id string, subject pageAccessSubject) (bool, error) {
	kind, err := loadDeletionHoldKind(app, id)
	if err != nil {
		return false, err
	}
	switch kind {
	case deletionHoldTemplate:
		return true, deleteHeldDatabaseTemplate(app, workspaceID, id, subject)
	case deletionHoldDatabase:
		return true, deleteHeldTrashedDatabase(app, workspaceID, id, subject)
	}
	return false, nil
}

// heldKindAuthorityRevision is the revision a row's or a template's restore
// asks for, once it is back in the trash; 0 for any other.
func heldKindAuthorityRevision(app core.App, id string) int {
	// dropped read: the answer's revision only; unread, the restore asks it again
	if authority, err := loadDatabaseRowPageAuthority(app, id); err == nil {
		return authority.AuthorityRevision
	}
	revision := 0
	// dropped read: as above; a template not found answers 0, as a page does
	if err := app.DB().NewQuery(`
		SELECT [[authority_revision]] FROM {{leafen_database_toolbar_template_state}} WHERE [[template_id]] = {:id}
	`).Bind(dbx.Params{"id": id}).Row(&revision); err != nil {
		return 0
	}
	return revision
}
