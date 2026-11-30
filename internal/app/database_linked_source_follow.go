package app

import (
	"encoding/json"
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The databases a write holds link their sources through the databases that
// own them once it is made (database_source_membership.go): a linked
// database taken out of the trash, or written again by an undo or a screen
// that hadn't heard, after its source moved or came back under a new block,
// follows as those standing on their pages did then. Written as it was, the
// link was refused ("The database to link was not found."), and a linked
// database in the trash couldn't come back.

// changeDatabaseBlocks are the database blocks a change writes, the last
// write of each in the change's order, and the blocks it deletes.
type changeDatabaseBlocks struct {
	order   []string
	written map[string]databaseContainerBlockContent
	deleted map[string]bool
	// owners are the databases that own each source now, out of the trash first.
	owners map[string][]string
}

func readChangeDatabaseBlocks(operations []graphOperation) changeDatabaseBlocks {
	change := changeDatabaseBlocks{
		written: map[string]databaseContainerBlockContent{}, deleted: map[string]bool{}, owners: map[string][]string{},
	}
	for _, operation := range operations {
		switch {
		case operation.Kind == graphOperationKindUpsertBlock && operation.Block != nil &&
			operation.Block.Type == graphBlockTypeInlineDatabase:
			// One that doesn't parse is refused when the change is checked.
			content, err := parseDatabaseContainerBlockContent(operation.Block.Content)
			if err != nil {
				continue
			}
			if _, seen := change.written[operation.Block.ID]; !seen {
				change.order = append(change.order, operation.Block.ID)
			}
			change.written[operation.Block.ID] = content
			delete(change.deleted, operation.Block.ID)
		case operation.Kind == graphOperationKindDeleteBlock && operation.Deletion != nil:
			change.deleted[operation.Deletion.BlockID] = true
			delete(change.written, operation.Deletion.BlockID)
		}
	}
	return change
}

// followWrittenLinks points each link of the databases the write holds at
// the database that owns its source once the write is made.
func (change changeDatabaseBlocks) followWrittenLinks(
	app core.App, owner, workspaceID string, operations []graphOperation,
) ([]graphOperation, error) {
	for index, operation := range operations {
		if operation.Kind != graphOperationKindUpsertBlock || operation.Block == nil ||
			operation.Block.Type != graphBlockTypeInlineDatabase {
			continue
		}
		content, err := parseDatabaseContainerBlockContent(operation.Block.Content)
		if err != nil {
			continue
		}
		linked := content.linkedMemberList()
		followed := false
		for member := range linked {
			through, sourceID := linked[member].SourceContainerID, linked[member].DataSourceID
			if through == "" {
				continue
			}
			taker, err := change.ownerOf(app, owner, workspaceID, through, sourceID)
			if err != nil {
				return nil, err
			}
			if taker != "" && taker != through {
				linked[member].SourceContainerID, followed = taker, true
			}
		}
		if !followed {
			continue
		}
		stored := map[string]any{}
		if err := json.Unmarshal(operation.Block.Content, &stored); err != nil {
			continue
		}
		block := *operation.Block
		if block.Content, err = json.Marshal(withDatabaseContainerMembers(stored, content.ownDataSourceIDs(), linked)); err != nil {
			return nil, err
		}
		operations[index].Block = &block
	}
	return operations, nil
}

// ownerOf is the database a link through another to a source goes through
// once the change is made: that other while it owns the source then, or
// else the one that does — one the change writes owning it, or else the one
// that owns it now, unless the change deletes it or writes it without the
// source; "" when none does.
func (change changeDatabaseBlocks) ownerOf(
	app core.App, ownerID, workspaceID, through, sourceID string,
) (string, error) {
	owns := func(id string) bool {
		content, written := change.written[id]
		return written && !content.LinkedDatabaseSource && slices.Contains(content.dataSourceIDs(), sourceID)
	}
	if owns(through) {
		return through, nil
	}
	owners, known := change.owners[sourceID]
	if !known {
		// One out of the trash before one in it.
		if err := app.DB().NewQuery(`
			SELECT [[membership]].[[container_id]]
			FROM {{leafen_database_container_sources}} AS [[membership]]
			JOIN {{leafen_database_containers}} AS [[container]] ON [[container]].[[id]] = [[membership]].[[container_id]]
			WHERE [[membership]].[[owner]] = {:owner} AND [[membership]].[[workspace_id]] = {:workspaceId}
				AND [[membership]].[[data_source_id]] = {:sourceId} AND [[membership]].[[source_container_id]] = ''
				AND [[container]].[[kind]] = 'source'
			ORDER BY EXISTS (
				SELECT 1 FROM {{leafen_database_container_trash}} AS [[trash]]
				WHERE [[trash]].[[container_id]] = [[container]].[[id]]
			), [[container]].[[id]]
		`).Bind(dbx.Params{
			"owner": ownerID, "workspaceId": workspaceID, "sourceId": sourceID,
		}).Column(&owners); err != nil {
			return "", err
		}
		change.owners[sourceID] = owners
	}
	standing := func(id string) bool {
		_, written := change.written[id]
		return !written && !change.deleted[id]
	}
	if slices.Contains(owners, through) && standing(through) {
		return through, nil
	}
	for _, id := range change.order {
		if owns(id) {
			return id, nil
		}
	}
	for _, id := range owners {
		if standing(id) {
			return id, nil
		}
	}
	return "", nil
}
