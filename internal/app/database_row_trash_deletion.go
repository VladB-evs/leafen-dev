package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A row deleted for good, like a page, is gone from its first moment
// (page_deletion_hold.go). When its 30 days end, or the workspace's owner
// deletes it at once from 보안 › 데이터 보존, its trash event goes to the
// database deletion lifecycle, which takes each row away in its own turns a
// moment later. In the step that lifts the 30 days' fence each row takes its
// deletion job's fence instead, as a page takes its deletion job's
// (admitPagePermanentDelete): until the job takes the row away its page reads
// as a page being deleted does (page_deletion_running.go), and never again
// as an item in the trash (2026-11-30: for the moment between, its page,
// content graph, access and row page read it as one, a mention of it as
// open, and an agent's fetch found it).

// databaseRowTrashDeletion is a row of a trash event and the deletion job
// that takes it away.
type databaseRowTrashDeletion struct {
	RowID  string `db:"row_id"`
	PageID string `db:"page_id"`
	JobID  string
}

// admitDatabaseRowTrashEventDeletion hands every row of the trash event to
// the database deletion lifecycle, as a person or the system; the trash list
// leaves the rows out from then on. It names each row's job, or none for a
// row an earlier job has taken already.
func admitDatabaseRowTrashEventDeletion(app core.App, rootRowID string, subject pageAccessSubject) ([]databaseRowTrashDeletion, error) {
	rows := []databaseRowTrashDeletion{}
	if err := app.DB().NewQuery(`
		SELECT [[trash]].[[row_id]], [[row]].[[page_id]]
		FROM {{leafen_database_row_trash}} AS [[trash]]
		INDEXED BY [[idx_leafen_database_row_trash_root]]
		JOIN {{leafen_database_rows}} AS [[row]] ON [[row]].[[id]] = [[trash]].[[row_id]]
		WHERE [[trash]].[[root_row_id]] = {:rootId} AND [[trash]].[[deleting]] = 0
		ORDER BY [[trash]].[[row_id]]
	`).Bind(dbx.Params{"rootId": rootRowID}).All(&rows); err != nil {
		return nil, err
	}
	for index, row := range rows {
		requestID := "row-trash-delete:" + row.RowID
		admission, err := admitDatabaseMutationDeletionInTransactionBy(app, subject, row.PageID, databaseMutationInput{
			RequestID: requestID, MutationID: requestID,
			TargetKind: databaseMutationTargetRow, TargetID: row.RowID,
		})
		if err != nil {
			return nil, err
		}
		if admission.Job.Status == databaseMutationStatusPending {
			rows[index].JobID = admission.Job.ID
		}
	}
	if _, err := app.DB().NewQuery(`
		UPDATE {{leafen_database_row_trash}} SET [[deleting]] = 1 WHERE [[root_row_id]] = {:rootId}
	`).Bind(dbx.Params{"rootId": rootRowID}).Execute(); err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		notifyDatabaseMutationDeletionAfterCommit(app)
	}
	return rows, nil
}

// deleteHeldDatabaseRowTrashEvent ends a row's 30 days and deletes its trash
// event, each row behind its job's fence until the job takes it away. Called
// in the step that ends the hold (endDeletionHoldAndDelete), so the rows go
// from one fence to the other with no moment between; the pages under them
// go with them (admitDatabaseRowSubPagesDeletion).
func deleteHeldDatabaseRowTrashEvent(app core.App, workspaceID, rootRowID string, subject pageAccessSubject) error {
	if err := endPageDeletionHold(app, workspaceID, rootRowID); err != nil {
		return err
	}
	rowIDs := []string{}
	if err := app.DB().NewQuery(`
		SELECT [[row_id]] FROM {{leafen_database_row_trash}}
		INDEXED BY [[idx_leafen_database_row_trash_root]] WHERE [[root_row_id]] = {:rootId} AND [[deleting]] = 0
		ORDER BY [[row_id]]
	`).Bind(dbx.Params{"rootId": rootRowID}).Column(&rowIDs); err != nil {
		return err
	}
	if err := admitDatabaseRowSubPagesDeletion(app, subject, workspaceID, rowIDs); err != nil {
		return err
	}
	deletions, err := admitDatabaseRowTrashEventDeletion(app, rootRowID, subject)
	if err != nil {
		return err
	}
	for _, deletion := range deletions {
		if deletion.JobID == "" {
			continue
		}
		// The job's last turn takes the row's page away with the row
		// (leafen_database_row_page_record_delete), and its fence with it.
		if _, err := app.DB().NewQuery(`
			UPDATE {{leafen_pages}} SET [[deletion_job_id]] = {:jobId}
			WHERE [[id]] = {:rowId} AND [[workspace]] = {:workspaceId} AND [[data_source_id]] != ''
		`).Bind(dbx.Params{"jobId": deletion.JobID, "rowId": deletion.RowID, "workspaceId": workspaceID}).Execute(); err != nil {
			return err
		}
	}
	return nil
}

// A row deleted for good takes the pages under its page with it, as a page
// deleted for good takes its sub-pages (page_permanent_delete_cleanup.go):
// they were in the trash with it, out of everyone's sight with it for its 30
// days, and the person asked for all of it gone. Left to the row's own
// deletion, its last turn put them at the top of the trash as pages trashed
// on their own (leafen_database_row_page_body_blocks_delete), so pages
// someone deleted for good came back, with 30 more days (2026-11-30). In the
// step that deletes the rows, each page right under one takes its own
// deletion job, as one in the trash deleted for good on its own does; the
// job takes the pages under it. A row's page sent to the trash and not
// deleted for good keeps the pages under it, to come back with it.

// admitDatabaseRowSubPagesDeletion hands each page right under the rows'
// pages, or under the database pages of the databases on them at any depth
// (pagePermanentDeleteDatabasePagesSQL), which go with the rows, to the page
// deletion lifecycle, behind its job's fence from this step on: one in its
// own 30 days ends them here and goes with the rows, and one a deletion job
// has already goes on with it. A legal hold on one of those database pages
// refuses the rows' deletion, as one on the rows does.
func admitDatabaseRowSubPagesDeletion(app core.App, subject pageAccessSubject, workspaceID string, rowIDs []string) error {
	for _, rowID := range rowIDs {
		if err := assertNoLegalHoldOnDatabasePages(app, workspaceID, "", rowID); err != nil {
			return err
		}
		pages := []struct {
			ID            string `db:"id"`
			DeletionJobID string `db:"deletion_job_id"`
		}{}
		if err := app.DB().NewQuery(pagePermanentDeleteDatabasePagesSQL() + `
			SELECT [[id]], [[deletion_job_id]] FROM {{leafen_pages}}
			WHERE [[parent_id]] IN (SELECT {:parentId} UNION ALL SELECT [[id]] FROM [[database_pages]])
				AND [[workspace]] = {:workspaceId} AND [[data_source_id]] = ''
			ORDER BY [[id]]
		`).Bind(dbx.Params{"parentId": rowID, "workspaceId": workspaceID}).All(&pages); err != nil {
			return err
		}
		for _, page := range pages {
			if pageDeletionHoldFence(page.DeletionJobID) {
				if err := endPageDeletionHold(app, workspaceID, page.ID); err != nil {
					return err
				}
			} else if page.DeletionJobID != "" {
				continue
			}
			if _, err := admitPagePermanentDelete(app, subject, page.ID, "row-sub-page-delete:"+page.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
