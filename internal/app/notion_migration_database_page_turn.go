package app

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A database a run made in a page that the source has turned into a page of
// its own since — Notion's block menu "페이지로 전환", a linked database's
// too — comes in a run again as a page made in its place
// (discoverNotionDatabaseChunk), its block staged in it, while the block an
// earlier run made stands in the page still. The move a run again makes of a
// block the source moved to another page (notion_migration_block_page_move.go)
// can't take it there: a block moved into a database's page becomes its row
// (admitBlockMove). So the run turns it into its page as Leafen's own turn
// does (notion_database_turn.go): the page made a page, the database's block
// moved into it, waited for a while at a time, and the page made the
// database's page again, a linked one named by the page-kind change as
// Notion names it (beforeTurnContent, database_turn_linked_name.go). A block
// somebody moved to another page in Leafen since stays where they put it, as
// a block the source moved does. Before 2026-12-02 the run left the
// database's block where it was and its page empty.

// notionMigrationTurnMoveWait is how long a turn moves a database into its
// page before it lets the next job in; the run's step comes again after.
const notionMigrationTurnMoveWait = 5 * time.Second

// turnAndRehomeNotionMigrationBlocks turns into their pages the databases the
// source turned into pages of their own, then tells the ledger where its
// blocks stand (rehomeNotionMigrationBlocks); true while a database is still
// moving into its page.
func (r *durableJobRunner) turnAndRehomeNotionMigrationBlocks(
	ctx context.Context, job storedJob, payload *notionImportJobPayload,
) (bool, error) {
	holders := []string{}
	if err := r.app.DB().NewQuery(`
		SELECT [[source_id]] FROM {{leafen_notion_import_sources}}
		WHERE [[job_id]]={:jobId} AND [[kind]]='page' AND substr([[source_id]], 1, length({:prefix}))={:prefix}
		ORDER BY [[sequence]]
	`).Bind(dbx.Params{"jobId": job.ID, "prefix": notionDatabaseRootPageSourceID("")}).Column(&holders); err != nil {
		return false, err
	}
	for _, holder := range holders {
		moving, err := r.turnNotionMigrationDatabasePage(ctx, job, payload, holder)
		if err != nil || moving {
			return moving, err
		}
	}
	return false, rehomeNotionMigrationBlocks(r.app, payload.MigrationID)
}

// notionMigrationBlockStays says a block a migration's run made stands on
// the page where its last run left it, as its ledger keeps it.
func notionMigrationBlockStays(app core.App, migrationID, sourceID, pageID string) (bool, error) {
	ledgerPage := ""
	err := app.DB().NewQuery(`
		SELECT [[page_id]] FROM {{leafen_notion_migration_ledger}}
		WHERE [[migration_id]]={:migrationId} AND [[source_id]]={:sourceId} AND [[kind]]='block'
	`).Bind(dbx.Params{"migrationId": migrationID, "sourceId": sourceID}).Row(&ledgerPage)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil && ledgerPage == pageID, err
}

// turnNotionMigrationDatabasePage brings one database into the page of its
// own this run made for it, when its block stands in another page where an
// earlier run left it; true while it is still moving there.
func (r *durableJobRunner) turnNotionMigrationDatabasePage(
	ctx context.Context, job storedJob, payload *notionImportJobPayload, holder string,
) (bool, error) {
	databaseID := strings.TrimPrefix(holder, notionDatabaseRootPageSourceID(""))
	pageID, err := notionImportMappedID(r.app, job.ID, holder, "page")
	if err != nil || pageID == "" {
		return false, err
	}
	// A linked database's block is named after it, any other's after its block.
	blockSource, blockID := "", ""
	for _, source := range []string{databaseID, databaseID + ":block"} {
		made, err := notionImportMappedID(r.app, job.ID, source, "block")
		if err != nil {
			return false, err
		}
		if made != "" {
			blockSource, blockID = source, made
			break
		}
	}
	if blockID == "" {
		return false, nil
	}
	block, found, err := loadStoredNotionBlock(r.app, blockID)
	if err != nil || !found {
		return false, err
	}
	turn := databaseTurn{actorID: job.Owner, name: "notion-migration-turn-" + job.ID, authorize: func(id string) func(core.App) (pageAuthorization, error) {
		return func(txApp core.App) (pageAuthorization, error) {
			return authorizePageBody(txApp, job.Owner, id, permissionWorkspaceWrite)
		}
	}}
	// A move this run started goes on until it lands.
	requestID := "notion-migration-turn-" + job.ID + ":" + blockID
	if started, err := loadStoredJobByRequest(r.app, job.Owner, requestID); err == nil {
		return r.landNotionMigrationTurn(ctx, turn, started.ID, pageID)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	page, err := r.app.FindRecordById(pagesCollection, pageID)
	if err != nil || block.PageID == pageID {
		return false, err
	}
	// One somebody moved in Leafen since stays; its page waits empty, as a
	// database's page whose database stays elsewhere.
	if stays, err := notionMigrationBlockStays(r.app, payload.MigrationID, blockSource, block.PageID); err != nil || !stays {
		return false, err
	}
	if _, standing, err := loadDatabasePageBlock(r.app, payload.AuthorityOwnerID, pageID); err != nil || standing {
		return false, err
	}
	if isFullPageDatabase(page) {
		if err := turn.setKind(ctx, r.ygo, pageID, pageKindPage); err != nil {
			return false, notionMigrationTurnRefused(err)
		}
	}
	admission, err := admitBlockMove(r.app, job.Owner, block.PageID, blockID, blockMoveInput{
		RequestID: requestID, DestinationPageID: pageID, Operation: blockMoveOperationMove,
	})
	failure := &blockMoveFailure{}
	if errors.As(err, &failure) || errors.Is(err, errBlockMoveConflict) || errors.Is(err, errBlockMoveNotFound) || isPermissionDenied(err) {
		// One that can't move stays where it is, its page an ordinary one.
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return r.landNotionMigrationTurn(ctx, turn, admission.Job.ID, pageID)
}

// landNotionMigrationTurn moves a database into its page a while, and once
// it is there makes the page the database's; true while it is still moving.
func (r *durableJobRunner) landNotionMigrationTurn(ctx context.Context, turn databaseTurn, moveJobID, pageID string) (bool, error) {
	phase, err := driveDataSourceMove(ctx, r.app, moveJobID, notionMigrationTurnMoveWait)
	switch {
	case err != nil:
		return false, err
	case phase == blockMovePhaseFailed:
		return false, nil
	case phase != blockMovePhaseCompleted:
		if runner, ok := r.app.Store().Get(durableJobRunnerStoreKey).(*durableJobRunner); ok {
			runner.notify()
		}
		return true, nil
	}
	page, err := r.app.FindRecordById(pagesCollection, pageID)
	if err != nil || isFullPageDatabase(page) {
		return false, err
	}
	return false, notionMigrationTurnRefused(turn.setKind(ctx, r.ygo, pageID, pageKindDatabase))
}

// notionMigrationTurnRefused passes by a page the person may not change now,
// which stays as it is, as the run's moves do.
func notionMigrationTurnRefused(err error) error {
	if isPermissionDenied(err) {
		return nil
	}
	return err
}
