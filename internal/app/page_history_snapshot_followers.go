package app

import (
	"database/sql"
	"encoding/json"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// followGoneBlocks gives each block that came after one the change moved or
// deleted the block it follows now. The history keeps the page's order as each
// block's predecessor, and a version's snapshot follows those links from the
// first block: a block left naming one that went elsewhere cut the snapshot
// off there, so moving a block to its parent's end hid the rest of the page
// from the version's preview. Blocks before the change's own, whose places
// finish doesn't read, are found by the links themselves.
func (capture *pageHistoryGraphCapture) followGoneBlocks(
	app core.App, pageID string,
	current map[string]pageHistoryProjectionBlock, desiredAfter map[string]string,
) error {
	gone := make([]string, 0, len(capture.changedIDs)+len(capture.deletedIDs))
	for id := range capture.changedIDs {
		gone = append(gone, id)
	}
	for id := range capture.deletedIDs {
		gone = append(gone, id)
	}
	if len(gone) == 0 {
		return nil
	}
	encoded, err := json.Marshal(gone)
	if err != nil {
		return err
	}
	followers := []string{}
	if err := app.DB().NewQuery(`
		SELECT [[block_id]] FROM {{leafen_page_history_block_spans}}
		INDEXED BY [[idx_leafen_page_history_block_spans_successor]]
		WHERE [[page_id]]={:pageId} AND [[after_id]] IN (SELECT [[value]] FROM json_each({:gone}))
			AND [[valid_through]] IS NULL
	`).Bind(dbx.Params{"pageId": pageID, "gone": string(encoded)}).Column(&followers); err != nil {
		return err
	}
	for _, id := range followers {
		if _, placed := desiredAfter[id]; placed {
			continue
		}
		if _, deleted := capture.deletedIDs[id]; deleted {
			if _, recreated := current[id]; !recreated {
				continue
			}
		}
		block, found, err := loadPageHistoryProjectionBlock(app, pageID, id)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		before, err := pageHistoryBlockBefore(app, pageID, block)
		if err != nil {
			return err
		}
		current[id], desiredAfter[id] = block, before
	}
	return nil
}

// pageHistoryBlockBefore is the block before one in the page's order: the one
// before it under its parent, else the last block before its parent's.
func pageHistoryBlockBefore(app core.App, pageID string, block pageHistoryProjectionBlock) (string, error) {
	var id string
	err := app.DB().NewQuery(`
		SELECT [[id]] FROM {{leafen_blocks}}
		WHERE ` + pageHistoryBlockOwnerSQL + ` AND [[page_id]]={:pageId} AND [[parent_id]]={:parentId}
			AND ([[position]],[[id]])<({:position},{:id})
		ORDER BY [[position]] DESC,[[id]] DESC LIMIT 1
	`).Bind(dbx.Params{
		"pageId": pageID, "parentId": block.ParentID, "position": block.Position, "id": block.ID,
	}).Row(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return pageHistoryPredecessorBeforeParent(app, pageID, block.ParentID)
	}
	return id, err
}
