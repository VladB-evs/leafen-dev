package app

import (
	"database/sql"
	"errors"
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The pages a permanent deletion finds under each page it takes are read
// before its turn's write transaction, as the legal holds it judges are
// (page_permanent_delete_hold_judgements.go). Finding the next page under a
// page walks the database pages that go with it — a database's 50,000 pages
// with it — and the turn walked them inside its transaction for each page it
// found under the page and once more to see none was left, holding the one
// write connection, every person's write waiting, for as long as the walks
// took: on a NAS about 1.3 s for a page holding such a database, and 8–10 s
// for one with ten sub-pages (2026-12-03). The pages under a page are now
// walked once for what a turn may find there, on the read side; they can't
// change meanwhile, as the deletion's fence keeps every write out of them,
// and the transaction reads each page it finds again by its key. A page the
// turn comes to whose pages weren't read before it ends the turn, for the
// next turn to read them first; its first step walks in the transaction what
// wasn't read, so every turn goes on, and a turn run inside a caller's
// transaction walks there as before.

// errPagePermanentDeleteTurnEnds ends a deletion's turn where what was read
// before it ends.
var errPagePermanentDeleteTurnEnds = errors.New("the deletion's turn ends where its reads end")

// pagePermanentDeleteChild is a page found under a page a deletion takes.
type pagePermanentDeleteChild struct {
	ID            string `db:"id"`
	Owner         string `db:"owner"`
	DeletionJobID string `db:"deletion_job_id"`
}

// pageChildrenRead is, in ID order, the pages under a page after the cursor
// its finding was at; complete when no page was left after them.
type pageChildrenRead struct {
	after    string
	pageIDs  []string
	complete bool
}

// pagePermanentDeleteFindings are the pages under the pages a turn finds
// next, read before it; read false for a turn that walks in its transaction.
type pagePermanentDeleteFindings struct {
	read  bool
	pages map[string]pageChildrenRead
}

// readPagePermanentDeleteFindingsBefore reads them for a deletion finding its
// pages: for the pages it finds next, in the order it goes, as many pages
// under each as a turn's steps reach — a step for each page found and one for
// the end of the page's. It reads those as deep as the first only: a page a
// turn finds is one deeper, and may come in its order before pages found
// there already.
func readPagePermanentDeleteFindingsBefore(app core.App, jobID string) (pagePermanentDeleteFindings, error) {
	findings := pagePermanentDeleteFindings{}
	if app.IsTransactional() {
		return findings, nil
	}
	job, err := loadPagePermanentDeleteJobByID(app, jobID)
	if errors.Is(err, sql.ErrNoRows) {
		// The turn answers a job that isn't there.
		return findings, nil
	}
	if err != nil || job.Status == pagePermanentDeleteStatusCompleted || job.Phase != pagePermanentDeletePhaseDiscovering {
		return findings, err
	}
	items := []storedPagePermanentDeleteItem{}
	if err := app.DB().NewQuery(`
		SELECT [[page_id]], [[depth]], [[discovery_cursor]] FROM {{leafen_page_permanent_delete_items}}
		WHERE [[job_id]] = {:jobId} AND [[discovered]] = 0
		ORDER BY [[depth]], [[page_id]] LIMIT {:limit}
	`).Bind(dbx.Params{"jobId": job.ID, "limit": maxPagePermanentDeleteItemsPerRequest}).All(&items); err != nil {
		return findings, err
	}
	findings = pagePermanentDeleteFindings{read: true, pages: make(map[string]pageChildrenRead, len(items))}
	for index, steps := 0, 0; index < len(items) && steps < maxPagePermanentDeleteItemsPerRequest; index++ {
		item := items[index]
		if item.Depth != items[0].Depth {
			break
		}
		children, err := pagePermanentDeleteChildrenAfter(
			app, job.WorkspaceID, item.PageID, item.DiscoveryCursor, maxPagePermanentDeleteItemsPerRequest+1,
		)
		if err != nil {
			return pagePermanentDeleteFindings{}, err
		}
		read := pageChildrenRead{after: item.DiscoveryCursor, complete: len(children) <= maxPagePermanentDeleteItemsPerRequest}
		for _, child := range children[:min(len(children), maxPagePermanentDeleteItemsPerRequest)] {
			read.pageIDs = append(read.pageIDs, child.ID)
		}
		findings.pages[item.PageID] = read
		steps += len(read.pageIDs) + 1
	}
	return findings, nil
}

// nextPagePermanentDeleteChild is the page the item's finding comes to next,
// found false at the end of the item's pages: as read before the turn, else
// walked in the transaction while it may walk (errPagePermanentDeleteTurnEnds
// when it may not).
func nextPagePermanentDeleteChild(
	app core.App, job storedPagePermanentDeleteJob, item storedPagePermanentDeleteItem,
	findings pagePermanentDeleteFindings, mayWalk bool,
) (pagePermanentDeleteChild, bool, error) {
	if pageID, found, read := findings.next(item); read && !found {
		return pagePermanentDeleteChild{}, false, nil
	} else if read {
		child := pagePermanentDeleteChild{}
		err := app.DB().NewQuery(`
			SELECT [[id]], [[owner]], [[deletion_job_id]] FROM {{leafen_pages}}
			WHERE [[id]] = {:pageId} AND [[workspace]] = {:workspaceId} AND [[data_source_id]] = ''
		`).Bind(dbx.Params{"pageId": pageID, "workspaceId": job.WorkspaceID}).One(&child)
		if !errors.Is(err, sql.ErrNoRows) {
			return child, err == nil, err
		}
	}
	if findings.read && !mayWalk {
		return pagePermanentDeleteChild{}, false, errPagePermanentDeleteTurnEnds
	}
	children, err := pagePermanentDeleteChildrenAfter(app, job.WorkspaceID, item.PageID, item.DiscoveryCursor, 1)
	if err != nil || len(children) == 0 {
		return pagePermanentDeleteChild{}, false, err
	}
	return children[0], true, nil
}

// next is the page after the item's cursor in what was read of its pages,
// read false where the read doesn't reach.
func (findings pagePermanentDeleteFindings) next(item storedPagePermanentDeleteItem) (string, bool, bool) {
	children, ok := findings.pages[item.PageID]
	if !ok {
		return "", false, false
	}
	at := 0
	if item.DiscoveryCursor != children.after {
		// The turn's own steps moved the cursor on through the pages read.
		if at = slices.Index(children.pageIDs, item.DiscoveryCursor) + 1; at == 0 {
			return "", false, false
		}
	}
	if at < len(children.pageIDs) {
		return children.pageIDs[at], true, true
	}
	return "", false, children.complete
}

// pagePermanentDeleteChildrenAfter reads, in ID order, up to limit pages
// under the page after the cursor: its sub-pages and those of the database
// pages that go with it (pagePermanentDeleteDatabasePagesSQL). The parents
// are one list, so each is looked up by key, and the rows by their page (+
// keeps the workspace out): "parent_id = page OR parent_id IN (its rows)"
// left SQLite no key, and each step read the workspace's pages from the
// cursor on and every row of the workspace (2026-11-18).
func pagePermanentDeleteChildrenAfter(
	app core.App, workspaceID, parentID, cursor string, limit int,
) ([]pagePermanentDeleteChild, error) {
	children := []pagePermanentDeleteChild{}
	err := app.DB().NewQuery(pagePermanentDeleteDatabasePagesSQL() + `
		SELECT [[id]], [[owner]], [[deletion_job_id]] FROM {{leafen_pages}}
		WHERE [[parent_id]] IN (SELECT {:parentId} UNION ALL SELECT [[id]] FROM [[database_pages]])
			AND +[[workspace]] = {:workspaceId} AND +[[data_source_id]] = '' AND +[[id]] > {:cursor}
		ORDER BY [[id]] LIMIT {:limit}
	`).Bind(dbx.Params{
		"workspaceId": workspaceID, "parentId": parentID, "cursor": cursor, "limit": limit,
	}).All(&children)
	return children, err
}
