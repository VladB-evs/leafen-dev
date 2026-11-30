package app

import (
	"encoding/json"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// databaseContainerBlocksAmong are the blocks among those deleted that have
// a database's records to go — a database's block, or one a database's
// records name — in their order. Only they are cleaned up one by one
// (2026-11-08: five statements for each block, a 20,100-block deletion ran
// 100,000 of them, for blocks with none, while it held the one write
// connection).
func databaseContainerBlocksAmong(app core.App, blockIDs []string) ([]string, error) {
	encoded, err := json.Marshal(blockIDs)
	if err != nil {
		return nil, err
	}
	containers := []string{}
	err = app.DB().NewQuery(`
		SELECT [[gone]].[[value]] FROM json_each({:ids}) AS [[gone]]
		WHERE EXISTS (SELECT 1 FROM {{leafen_blocks}} WHERE [[id]] = [[gone]].[[value]] AND [[type]] = {:database})
			OR EXISTS (SELECT 1 FROM {{leafen_database_containers}} WHERE [[id]] = [[gone]].[[value]])
			OR EXISTS (SELECT 1 FROM {{leafen_database_container_views}} WHERE [[container_id]] = [[gone]].[[value]])
			OR EXISTS (SELECT 1 FROM {{leafen_database_container_sources}} WHERE [[container_id]] = [[gone]].[[value]])
		ORDER BY [[gone]].[[key]]
	`).Bind(dbx.Params{"ids": string(encoded), "database": graphBlockTypeInlineDatabase}).Column(&containers)
	return containers, err
}
