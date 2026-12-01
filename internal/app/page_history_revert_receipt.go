package app

import (
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// storePageHistoryRevertReceipt keeps a revert's receipt at the history's
// frontier after it, so the same request again answers as it did, and the
// app's "한 일" says the person took that version's changes back
// (pageHistoryVersionRevertedBy). A revert of a page's only version, which
// leaves the page as it is, keeps one too. Its page's change keeps it
// unfinished (pageHistoryRevertUnfinished) until the steps after it are done.
func storePageHistoryRevertReceipt(
	app core.App, actorID, workspaceID, pageID, versionID, requestID, requestHash string, revision int,
) error {
	_, err := app.DB().Insert("leafen_page_history_restore_receipts", dbx.Params{
		"actor_id": actorID, "workspace_id": workspaceID,
		"page_id": pageID, "request_id": requestID,
		"request_hash": requestHash, "restored_version_id": versionID,
		"revision": revision, "created_at": time.Now().UTC().UnixMilli(),
	}).Execute()
	return err
}

// settlePageHistoryRevertReceipt finishes a revert's receipt once its last
// step is done, at the frontier its changes reached, after the receipt, so
// the same request again answers as the first did.
func settlePageHistoryRevertReceipt(app core.App, actorID, pageID, requestID, requestHash string) (int, error) {
	revision, err := pageHistorySnapshotFrontier(app, pageID)
	if err != nil {
		return 0, err
	}
	_, err = app.DB().NewQuery(`UPDATE {{leafen_page_history_restore_receipts}}
		SET [[revision]]={:revision}, [[request_hash]]={:hash}
		WHERE [[actor_id]]={:actor} AND [[request_id]]={:request} AND [[page_id]]={:page}`).
		Bind(dbx.Params{"revision": revision, "hash": requestHash, "actor": actorID, "request": requestID, "page": pageID}).Execute()
	return revision, err
}
