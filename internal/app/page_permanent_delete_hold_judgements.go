package app

import (
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The legal holds of what a permanent deletion takes are read before the
// write transaction that judges them. Reading them walks every page under
// the page — a database's 50,000 pages with it — and inside the transaction
// the walk held the one write connection, every person's write waiting, for
// as long as it took: the deletion's start (its admission) walked the whole
// tree, and its turn judging a page walked the database pages under it. The
// transaction then judges what was read while the organization's active
// holds are those it was read under (legalHoldScopesFingerprint), and reads
// it again itself when they changed in between; the pages read can't change,
// as a deletion's fence keeps every write out of them. A page moved under
// the page between the read and the start is met by the deletion's own
// finding and judging of its pages, as one moved there a moment after.

// legalHoldScopesFingerprint names the active legal holds of the workspace's
// organization and what each holds, "" while none is active: it changes
// whenever a hold is placed, widened, narrowed or released.
func legalHoldScopesFingerprint(app core.App, workspaceID string) (string, error) {
	if !tableKnown(app, organizationLegalHoldsTable) {
		return "", nil
	}
	var fingerprint string
	err := app.DB().NewQuery(`
		SELECT COALESCE(group_concat([[held]], ','), '') FROM (
			SELECT [[scope]].[[hold_id]] || ':' || [[scope]].[[kind]] || ':' || [[scope]].[[target_id]] AS [[held]]
			FROM {{leafen_workspaces}} AS [[workspace]]
			JOIN {{leafen_organization_legal_hold_scopes}} AS [[scope]] ON [[scope]].[[organization_id]] = [[workspace]].[[organization]]
			JOIN {{leafen_organization_legal_holds}} AS [[hold]] ON [[hold]].[[id]] = [[scope]].[[hold_id]]
				AND [[hold]].[[organization_id]] = [[scope]].[[organization_id]]
			WHERE [[workspace]].[[id]] = {:workspaceId} AND [[hold]].[[status]] = 'active'
			ORDER BY [[scope]].[[hold_id]], [[scope]].[[kind]], [[scope]].[[target_id]])
	`).Bind(dbx.Params{"workspaceId": workspaceID}).Row(&fingerprint)
	return fingerprint, err
}

// legalHoldsUnchanged is whether the workspace's organization holds what it
// held when the fingerprint was read.
func legalHoldsUnchanged(app core.App, workspaceID, fingerprint string) (bool, error) {
	now, err := legalHoldScopesFingerprint(app, workspaceID)
	return err == nil && now == fingerprint, err
}

// pageTreeHoldJudgement is the pages of a deletion's tree an active legal
// hold may keep, read before the deletion's transaction.
type pageTreeHoldJudgement struct {
	judged      bool
	workspaceID string
	holds       string
	target      legalHoldDeletionTarget
}

// judgePageTreeHoldsBefore reads the pages of the page's tree a hold may
// keep, outside a write transaction, for a deletion the actor may start;
// none for one under way, for a page the actor may not delete or one not
// found, which the deletion's transaction answers as before.
func judgePageTreeHoldsBefore(
	app core.App, subject pageAccessSubject, pageID, requestID string,
) (pageTreeHoldJudgement, error) {
	if app.IsTransactional() {
		return pageTreeHoldJudgement{}, nil
	}
	actorID := subject.actorID()
	if _, err := loadPagePermanentDeleteByRequest(app, actorID, requestID); !errors.Is(err, sql.ErrNoRows) {
		return pageTreeHoldJudgement{}, err
	}
	if _, err := loadPagePermanentDeleteByRoot(app, actorID, pageID); !errors.Is(err, sql.ErrNoRows) {
		return pageTreeHoldJudgement{}, err
	}
	authorization, err := subject.authorizePage(app, pageID, permissionWorkspaceOwner)
	if err != nil {
		return pageTreeHoldJudgement{}, nil
	}
	return judgeWorkspacePageTreeHolds(app, authorization.Workspace.WorkspaceID, pageID)
}

// judgeHeldPageTreeHoldsBefore is judgePageTreeHoldsBefore for a page whose
// 30 days end in a deletion (endDeletionHoldAndDelete): a row, a template or
// a database there is judged its own way, not by a page's tree.
func judgeHeldPageTreeHoldsBefore(app core.App, workspaceID, pageID string) (pageTreeHoldJudgement, error) {
	if app.IsTransactional() {
		return pageTreeHoldJudgement{}, nil
	}
	if kind, err := loadDeletionHoldKind(app, pageID); err != nil || kind != deletionHoldPage {
		return pageTreeHoldJudgement{}, err
	}
	return judgeWorkspacePageTreeHolds(app, workspaceID, pageID)
}

func judgeWorkspacePageTreeHolds(app core.App, workspaceID, pageID string) (pageTreeHoldJudgement, error) {
	holds, err := legalHoldScopesFingerprint(app, workspaceID)
	if err != nil {
		return pageTreeHoldJudgement{}, err
	}
	target, err := pageTreeKeptByLegalHold(app, workspaceID, pageID)
	if err != nil {
		return pageTreeHoldJudgement{}, err
	}
	return pageTreeHoldJudgement{judged: true, workspaceID: workspaceID, holds: holds, target: target}, nil
}

// assertNoLegalHoldInPageTree refuses the permanent deletion of a page while
// an active legal hold keeps a page of the tree it takes: the pages read
// before the transaction while the holds are those they were read under,
// else read here.
func assertNoLegalHoldInPageTree(
	app core.App, judgement pageTreeHoldJudgement, workspaceID, organizationID, pageID string,
) error {
	target := judgement.target
	unchanged := judgement.judged && judgement.workspaceID == workspaceID
	if unchanged {
		var err error
		if unchanged, err = legalHoldsUnchanged(app, workspaceID, judgement.holds); err != nil {
			return err
		}
	}
	if !unchanged {
		var err error
		if target, err = pageTreeKeptByLegalHold(app, workspaceID, pageID); err != nil {
			return err
		}
	}
	if len(target.PageIDs) == 0 {
		return nil
	}
	return assertNoActiveLegalHoldForPermanentDelete(app, organizationID, target)
}

// databasePageHoldJudgements are, for the next pages a deletion's turn
// judges, the database pages under each a hold may keep, read before the
// turn's transaction (advancePagePermanentDelete); a page the turn judges
// that wasn't read before it is read in it. A turn that is still finding
// the pages, with a hold active, ends where judging them begins
// (mayJudge false), for the next turn to read them first: read while
// finding, the same pages were read again before every turn of it.
type databasePageHoldJudgements struct {
	mayJudge bool
	holds    string
	targets  map[string]legalHoldDeletionTarget
}

// judgeDatabasePageHoldsBefore reads them for a deletion judging its pages,
// while a hold is active in its workspace's organization.
func judgeDatabasePageHoldsBefore(app core.App, jobID string) (databasePageHoldJudgements, error) {
	judgements := databasePageHoldJudgements{mayJudge: true}
	if app.IsTransactional() {
		return judgements, nil
	}
	job, err := loadPagePermanentDeleteJobByID(app, jobID)
	if errors.Is(err, sql.ErrNoRows) {
		// The turn answers a job that isn't there.
		return judgements, nil
	}
	if err != nil || job.Status == pagePermanentDeleteStatusCompleted ||
		job.Phase != pagePermanentDeletePhaseDiscovering && job.Phase != pagePermanentDeletePhaseAuthorizing {
		return judgements, err
	}
	if active, err := workspaceLegalHoldActive(app, job.WorkspaceID); err != nil || !active {
		return judgements, err
	}
	if job.Phase == pagePermanentDeletePhaseDiscovering {
		judgements.mayJudge = false
		return judgements, nil
	}
	if judgements.holds, err = legalHoldScopesFingerprint(app, job.WorkspaceID); err != nil {
		return judgements, err
	}
	pageIDs := []string{}
	if err := app.DB().NewQuery(`
		SELECT [[page_id]] FROM {{leafen_page_permanent_delete_items}}
		WHERE [[job_id]] = {:jobId} AND [[authorized]] = 0
		ORDER BY [[depth]], [[page_id]] LIMIT {:limit}
	`).Bind(dbx.Params{"jobId": job.ID, "limit": maxPagePermanentDeleteItemsPerRequest}).Column(&pageIDs); err != nil {
		return judgements, err
	}
	judgements.targets = make(map[string]legalHoldDeletionTarget, len(pageIDs))
	for _, pageID := range pageIDs {
		if judgements.targets[pageID], err = databasePagesKeptByLegalHold(app, job.WorkspaceID, pageID); err != nil {
			return judgements, err
		}
	}
	return judgements, nil
}

// assertNoLegalHoldOnJudgedDatabasePages is assertNoLegalHoldOnDatabasePages
// for a page of a deletion's turn, with what was read before the turn while
// the holds are those it was read under.
func assertNoLegalHoldOnJudgedDatabasePages(
	app core.App, judgements databasePageHoldJudgements, job storedPagePermanentDeleteJob, pageID string,
) error {
	target, judged := judgements.targets[pageID]
	if judged {
		var err error
		if judged, err = legalHoldsUnchanged(app, job.WorkspaceID, judgements.holds); err != nil {
			return err
		}
	}
	if !judged {
		return assertNoLegalHoldOnDatabasePages(app, job.WorkspaceID, job.OrganizationID, pageID)
	}
	if len(target.PageIDs) == 0 {
		return nil
	}
	return assertNoLegalHoldOnHeldDatabasePages(app, job.OrganizationID, target)
}
