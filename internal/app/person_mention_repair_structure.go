package app

import (
	"encoding/json"
	"slices"
)

// The part of migration 878 a page's structure holds (person_mention_repair.go):
// database cells' spans, and blocks' table cells and captions. Each page's
// such mentions are written again in one change of its structure, as
// Leafen's own.

type personMentionRepairCell struct {
	PageID          string `db:"page_id"`
	WorkspaceID     string `db:"workspace_id"`
	RowID           string `db:"row_id"`
	PropertyID      string `db:"property_id"`
	DataSourceID    string `db:"data_source_id"`
	Position        string `db:"position"`
	SubitemParentID string `db:"subitem_parent_id"`
	Type            string `db:"type"`
	Value           string `db:"value"`
	Spans           string `db:"spans"`
}

// structure names them in database cells and in blocks' content.
func (repair *personMentionRepair) structure() error {
	cells := []personMentionRepairCell{}
	if err := repair.app.DB().NewQuery(`
		SELECT [[value]].[[page_id]], [[value]].[[workspace_id]], [[value]].[[row_id]], [[value]].[[property_id]],
			[[row]].[[data_source_id]], [[row]].[[position]], [[row]].[[subitem_parent_id]],
			[[value]].[[type]], [[value]].[[value]], [[value]].[[spans]]
		FROM {{leafen_database_row_values}} [[value]] JOIN {{leafen_database_rows}} [[row]] ON [[row]].[[id]] = [[value]].[[row_id]]
		WHERE ` + keptMentionsSQL("[[value]].[[spans]]") + `
		ORDER BY [[value]].[[page_id]], [[value]].[[row_id]], [[value]].[[property_id]]`).All(&cells); err != nil {
		return err
	}
	blocks := []storedNotionBlock{}
	if err := repair.app.DB().NewQuery(`SELECT [[id]], [[page_id]], [[parent_id]], [[position]], [[type]], [[content]]
		FROM {{leafen_blocks}} WHERE ` + keptMentionsSQL("[[content]]") + ` ORDER BY [[page_id]], [[id]]`).All(&blocks); err != nil {
		return err
	}
	pages := []string{}
	for _, cell := range cells {
		pages = append(pages, cell.PageID)
	}
	for _, block := range blocks {
		pages = append(pages, block.PageID)
	}
	slices.Sort(pages)
	for _, pageID := range slices.Compact(pages) {
		if err := repair.pageStructure(pageID, cells, blocks); err != nil {
			return err
		}
	}
	return nil
}

func (repair *personMentionRepair) pageStructure(pageID string, cells []personMentionRepairCell, blocks []storedNotionBlock) error {
	owner, workspaceID, found, err := repair.pageWorkspace(pageID)
	if err != nil || !found {
		return err
	}
	rowOperations, operations := []graphOperation{}, []graphOperation{}
	named := []personMentionRepaired{}
	rows := map[string]*graphDatabaseRow{}
	order := []string{}
	for _, cell := range cells {
		if cell.PageID != pageID {
			continue
		}
		spans := []map[string]json.RawMessage{}
		if json.Unmarshal([]byte(cell.Spans), &spans) != nil {
			continue
		}
		// A cell whose value isn't its spans' words is left as it is: what to write there isn't certain.
		before, _ := json.Marshal(personMentionSpansWords(spans))
		if string(before) != cell.Value {
			continue
		}
		cellNamed, err := repair.spans(workspaceID, spans, personMentionRepaired{
			place: "cell", workspaceID: workspaceID, pageID: pageID, rowID: cell.RowID, propertyID: cell.PropertyID,
		})
		if err != nil {
			return err
		}
		if len(cellNamed) == 0 {
			continue
		}
		value := graphRowValue{Type: cell.Type}
		encoded, err := json.Marshal(spans)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(encoded, &value.Spans); err != nil {
			return err
		}
		if value.Value, err = json.Marshal(personMentionSpansWords(spans)); err != nil {
			return err
		}
		row := rows[cell.RowID]
		if row == nil {
			var parent *string
			if cell.SubitemParentID != "" {
				subitem := cell.SubitemParentID
				parent = &subitem
			}
			row = &graphDatabaseRow{ID: cell.RowID, DataSourceID: cell.DataSourceID, Position: cell.Position,
				SubitemParentID: parent, Values: map[string]graphRowValue{}}
			rows[cell.RowID] = row
			order = append(order, cell.RowID)
		}
		row.Values[cell.PropertyID] = value
		named = append(named, cellNamed...)
	}
	for _, rowID := range order {
		rowOperations = append(rowOperations, graphOperation{Kind: graphOperationKindUpsertRow, Row: rows[rowID]})
	}
	for _, block := range blocks {
		if block.PageID != pageID {
			continue
		}
		var content any
		if json.Unmarshal([]byte(block.Content), &content) != nil {
			continue
		}
		position := 0
		blockNamed := []personMentionRepaired{}
		var failed error
		repair.contentMentions(content, false, func(span map[string]any) {
			at := position
			position++
			userID, _ := span["userId"].(string)
			text, _ := span["text"].(string)
			internal, words, ok, err := repair.person(workspaceID, userID, text)
			if err != nil && failed == nil {
				failed = err
			}
			if !ok {
				return
			}
			span["userId"], span["text"] = internal, words
			blockNamed = append(blockNamed, personMentionRepaired{place: "block_content", workspaceID: workspaceID, pageID: pageID,
				blockID: block.ID, position: at, oldUserID: userID, oldText: text, newUserID: internal, newText: words})
		})
		if failed != nil {
			return failed
		}
		if len(blockNamed) == 0 {
			continue
		}
		encoded, err := json.Marshal(content)
		if err != nil {
			return err
		}
		var parentID *string
		if block.ParentID != "" {
			parent := block.ParentID
			parentID = &parent
		}
		operations = append(operations, graphOperation{Kind: graphOperationKindUpsertBlock, Block: &graphBlock{
			ID: block.ID, ParentID: parentID, Position: block.Position, Type: block.Type, Content: encoded,
		}})
		named = append(named, blockNamed...)
	}
	if len(rowOperations)+len(operations) == 0 {
		return nil
	}
	batch, err := loadStructuralMutationBatch(repair.app, pageID, map[string]*structuralMutationBatch{})
	if err != nil {
		return err
	}
	// A database's cells are its records, kept as written by whoever wrote them last: Leafen's upkeep is no edit of a row.
	if len(rowOperations) > 0 {
		if err := applyDatabaseGraphMutationWithOptions(repair.app, batch.doc, owner, workspaceID, pageID, leafenSystemAuthorID,
			rowOperations, nil, databaseRecordMutationOptions{PreserveRowEditStamps: true, RowVersionsBy: leafenSystemAuthorID}); err != nil {
			return err
		}
	}
	if len(operations) > 0 {
		if _, err := applyStructuralGraphMutation(
			repair.app, batch.doc, owner, workspaceID, pageID, leafenSystemAuthorID, operations, false, nil,
		); err != nil {
			return err
		}
		if err := saveServerStructuralBatch(repair.app, owner, pageID, leafenSystemAuthorID, "person-mention-repair", batch, nil); err != nil {
			return err
		}
	}
	if err := markSearchDirtyByPageID(repair.app, pageID); err != nil {
		return err
	}
	if err := recordPageHistoryRewrite(repair.app, pageID, leafenSystemAuthorID, true); err != nil {
		return err
	}
	for _, one := range named {
		if one.place == "block_content" {
			if err := repair.toldOf(pageID, one.blockID, one.newUserID); err != nil {
				return err
			}
		}
	}
	return repair.record(named)
}

// contentMentions visits, in a set order, the person mentions in a block's
// rich text fields — its table's cells, its caption — keys in their order,
// so a mention's place is the same each time it is read.
func (repair *personMentionRepair) contentMentions(value any, richText bool, visit func(map[string]any)) {
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			repair.contentMentions(item, richText, visit)
		}
	case map[string]any:
		if richText && typed["mention"] == "person" {
			visit(typed)
			return
		}
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			repair.contentMentions(typed[key], richText || graphContentRichTextField(key), visit)
		}
	}
}
