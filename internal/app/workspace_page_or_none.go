package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// workspacePageOrNone is the page with id when it is the workspace's, nil
// when it isn't or isn't there; a read the database failed is kept in
// failed, for its caller to send up rather than take as no page.
func workspacePageOrNone(app core.App, ownerID, workspaceID, id string, failed *error) *core.Record {
	page, err := app.FindRecordById(pagesCollection, id)
	if storageFailure(err) {
		*failed = err
		return nil
	}
	if err != nil || page.GetString("owner") != ownerID || page.GetString("workspace") != workspaceID {
		return nil
	}
	return page
}
