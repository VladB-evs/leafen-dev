package app

import (
	"sort"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// loadListedSubpages names the direct subpages of a page, or a database page,
// exported without its subpages, so its body still shows where they sit: a
// page of a wiki's the wiki pages right under it too (pageWikiChildIDsSQL),
// whose parent is their data source.
func (document *workspaceExportDocument) loadListedSubpages(app core.App, job storedJob) error {
	payload := document.Payload
	if payload.Scope.Kind != workspaceExportScopePage || payload.Options.IncludeSubpages {
		return nil
	}
	rootID := payload.Scope.TargetID
	root, row := document.Pages[rootID], document.RowByID[rootID]
	if root == nil && row == nil {
		return nil
	}
	type listedSubpage struct {
		ID       string `db:"id"`
		Title    string `db:"title"`
		Icon     string `db:"icon"`
		IconType string `db:"icon_type"`
		Position string `db:"position"`
		Created  string `db:"created"`
	}
	// Every direct subpage, a thousand at a time in the order they were made.
	rows := []listedSubpage{}
	for afterCreated, afterID := "", ""; ; {
		page := []listedSubpage{}
		err := app.DB().NewQuery(`
			SELECT [[pages]].[[id]], [[pages]].[[title]], [[pages]].[[icon]], [[pages]].[[icon_type]], [[pages]].[[position]], [[pages]].[[created]]
			FROM {{leafen_pages}} AS [[pages]]
			WHERE [[pages]].[[workspace]] = {:workspaceId} AND [[pages]].[[owner]] = {:ownerId}
				AND [[pages]].[[id]] IN (SELECT [[id]] FROM {{leafen_pages}} WHERE [[parent_id]] = {:parentId}
					UNION ALL ` + pageWikiChildIDsSQL("{:parentId}") + `)
				AND [[pages]].[[notion_import_staging]] = FALSE
				AND [[pages]].[[in_trash]] = FALSE AND ` + databaseRowNotTrashedSQL("[[pages]].[[id]]") + `
				AND ({:afterId} = '' OR [[pages]].[[created]] > {:afterCreated}
					OR ([[pages]].[[created]] = {:afterCreated} AND [[pages]].[[id]] > {:afterId}))
			ORDER BY [[pages]].[[created]], [[pages]].[[id]] LIMIT 1000
		`).Bind(dbx.Params{
			"workspaceId": job.WorkspaceID, "ownerId": payload.AuthorityOwnerID, "parentId": rootID,
			"afterCreated": afterCreated, "afterId": afterID,
		}).All(&page)
		if err != nil {
			return err
		}
		rows = append(rows, page...)
		if len(page) < 1000 {
			break
		}
		afterCreated, afterID = page[len(page)-1].Created, page[len(page)-1].ID
	}
	var children []*workspaceExportDocPage
	if root != nil {
		children = root.Children
	} else {
		children = row.Children
	}
	for _, listed := range rows {
		if document.Pages[listed.ID] != nil {
			continue
		}
		child := &workspaceExportDocPage{
			ID: listed.ID, ParentID: rootID, Title: listed.Title, Icon: listed.Icon, IconType: listed.IconType,
			Position: listed.Position, Listed: true,
		}
		document.Pages[child.ID] = child
		children = append(children, child)
	}
	if root != nil {
		root.Children = children
	} else {
		row.Children = children
	}
	sort.SliceStable(children, func(left, right int) bool {
		if children[left].BodyPosition != children[right].BodyPosition {
			return children[left].BodyPosition < children[right].BodyPosition
		}
		return workspaceExportPositionLess(children[left].Position, children[left].ID,
			children[right].Position, children[right].ID)
	})
	return nil
}
