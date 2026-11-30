package app

import (
	"cmp"
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A version's snapshot follows the history's links, each block naming the one
// before it, from the first block. Histories written while a block moved to
// its parent's end left the one after its old place still naming it have
// versions whose links leave blocks out, which their previews showed as
// deleted. Such a version takes its order from the page's structure replayed to
// it, as its restore reads the page; the blocks themselves are the history's.

// pageHistorySpanStands keeps the history spans of a name that stand at a
// version.
func pageHistorySpanStands(span string) string {
	return span + `.[[valid_from]]<={:versionCursor} AND (` + span + `.[[valid_through]] IS NULL OR ` +
		span + `.[[valid_through]]>={:versionCursor})`
}

// pageHistorySnapshotReplayedOrder is a version's blocks in their order, for
// one whose links don't reach each of its blocks once; nil where they do, and
// where the snapshot is already being made.
func pageHistorySnapshotReplayedOrder(
	app core.App, pageID, versionID string, versionCursor int,
) ([]string, error) {
	var begun int
	if err := app.DB().NewQuery(`
		SELECT EXISTS(SELECT 1 FROM {{leafen_page_history_snapshot_jobs}} [[job]]
			WHERE [[job]].[[page_id]]={:pageId} AND [[job]].[[version_id]]={:versionId}
				AND [[job]].[[materialization_id]]={:id} AND ([[job]].[[status]]={:ready} OR EXISTS(
					SELECT 1 FROM {{leafen_page_history_snapshot_blocks}}
					WHERE [[materialization_id]]={:id})))
	`).Bind(dbx.Params{
		"pageId": pageID, "versionId": versionID, "ready": pageHistorySnapshotStatusReady,
		"id": pageHistorySnapshotMaterializationID(pageID, versionID),
	}).Row(&begun); err != nil || begun == 1 {
		return nil, err
	}
	holds, err := pageHistoryLinksHold(app, pageID, versionCursor)
	if err != nil || holds {
		return nil, err
	}
	state, err := materializePageHistoryParts(app, pageID, versionCursor, pageHistoryReplayStructure)
	if err != nil {
		return nil, err
	}
	metadata, err := structuralMetadata(state.Structural)
	if err != nil {
		return nil, err
	}
	parents := map[string]struct{}{"": {}}
	for _, entry := range metadata {
		parents[entry.ParentID] = struct{}{}
	}
	order := make([]string, 0, len(metadata))
	for parentID := range parents {
		children, err := structuralOrder(state.Structural, parentID)
		if err != nil {
			return nil, err
		}
		order = append(order, children...)
	}
	return order, nil
}

// pageHistoryLinksHold says a version's links reach each of its blocks once:
// no two blocks come after the same one, and the walk from the first block
// passes them all.
func pageHistoryLinksHold(app core.App, pageID string, versionCursor int) (bool, error) {
	params := dbx.Params{"pageId": pageID, "versionCursor": versionCursor}
	var blocks, after, walked int
	if err := app.DB().NewQuery(`
		SELECT COUNT(*), COUNT(DISTINCT [[span]].[[after_id]]) FROM {{leafen_page_history_block_spans}} [[span]]
		WHERE [[span]].[[page_id]]={:pageId} AND `+pageHistorySpanStands("[[span]]")).Bind(params).Row(&blocks, &after); err != nil {
		return false, err
	}
	if blocks != after {
		return false, nil
	}
	// UNION ends a walk that comes round; CROSS JOIN steps by key (page, after).
	if err := app.DB().NewQuery(`
		WITH RECURSIVE [[walk]]([[block_id]]) AS (
			SELECT [[span]].[[block_id]] FROM {{leafen_page_history_block_spans}} [[span]]
			WHERE [[span]].[[page_id]]={:pageId} AND [[span]].[[after_id]]='' AND ` + pageHistorySpanStands("[[span]]") + `
			UNION
			SELECT [[next]].[[block_id]] FROM [[walk]]
			CROSS JOIN {{leafen_page_history_block_spans}} [[next]] ON [[next]].[[after_id]]=[[walk]].[[block_id]]
			WHERE [[next]].[[page_id]]={:pageId} AND ` + pageHistorySpanStands("[[next]]") + `
		)
		SELECT COUNT(*) FROM [[walk]]
	`).Bind(params).Row(&walked); err != nil {
		return false, err
	}
	return walked == blocks, nil
}

// pageHistorySnapshotOrderedBlocks are a version's blocks in an order given,
// each parent's together, the parents in the page's order; a block the order
// doesn't name goes last under its parent.
func pageHistorySnapshotOrderedBlocks(
	app core.App, pageID string, versionCursor int, order []string,
) ([]pageHistorySnapshotSourceBlock, error) {
	rows := []pageHistorySnapshotSourceBlock{}
	if err := app.DB().NewQuery(`
		SELECT [[span]].[[block_id]],[[span]].[[parent_id]],[[span]].[[type]],[[span]].[[content]],
			[[span]].[[created_at]],[[span]].[[updated_at]],` + pageHistorySnapshotTextColumns("[[span]]") + `
		FROM {{leafen_page_history_block_spans}} [[span]]
		WHERE [[span]].[[page_id]]={:pageId} AND ` + pageHistorySpanStands("[[span]]") + `
	`).Bind(dbx.Params{"pageId": pageID, "versionCursor": versionCursor}).All(&rows); err != nil {
		return nil, err
	}
	place := make(map[string]int, len(order))
	for index, id := range order {
		place[id] = index
	}
	at := func(block pageHistorySnapshotSourceBlock) int {
		if index, named := place[block.BlockID]; named {
			return index
		}
		return len(order)
	}
	slices.SortStableFunc(rows, func(a, b pageHistorySnapshotSourceBlock) int {
		return cmp.Or(cmp.Compare(a.ParentID, b.ParentID), cmp.Compare(at(a), at(b)), cmp.Compare(a.BlockID, b.BlockID))
	})
	return rows, nil
}
