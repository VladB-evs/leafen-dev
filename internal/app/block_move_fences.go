package app

import (
	"encoding/json"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The pages a block move or copy holds while it runs (blockMoveActiveFenceSQL,
// block_move_turns.go), asked of one page, of several, or in a query.

func blockMovePageFenceActive(app core.App, pageID string) (bool, error) {
	return blockMoveSetFenceActive(app, []string{pageID})
}

func blockMovePageUnfencedSQL(pageExpression string) string {
	return `NOT EXISTS (SELECT 1 FROM {{leafen_block_move_jobs}} [[move]] WHERE ` + blockMoveActiveFenceSQL("[[move]]") +
		` AND ([[move]].[[source_page_id]]=` + pageExpression + ` OR [[move]].[[destination_page_id]]=` + pageExpression + `))`
}

func blockMoveSetFenceActive(app core.App, pageIDs []string) (bool, error) {
	if len(pageIDs) == 0 {
		return false, nil
	}
	encoded, err := json.Marshal(pageIDs)
	if err != nil {
		return false, err
	}
	var active int
	err = app.DB().NewQuery(`SELECT EXISTS(SELECT 1 FROM {{leafen_block_move_jobs}} [[move]] WHERE ` + blockMoveActiveFenceSQL("[[move]]") +
		` AND ([[move]].[[source_page_id]] IN (SELECT [[value]] FROM json_each({:pageIds}))` +
		` OR [[move]].[[destination_page_id]] IN (SELECT [[value]] FROM json_each({:pageIds}))))`).
		Bind(dbx.Params{"pageIds": string(encoded)}).Row(&active)
	return active != 0, err
}
