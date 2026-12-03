package app

import (
	"maps"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/reearth/ygo/crdt"
)

// A mention of someone a move kept (notion_block_person_mention.go) holds,
// beside the ID it keeps them by, what the move knew of them — notionUser,
// leafenUser: their name and email — which Settings › People › Imported
// people reads to name them and offer the account with their email. A
// change that writes a block's text anew from its runs — the public API's
// block update, an agent's Markdown write — writes each run's formatting
// alone, and the mention lost that record (2026-12-01: a moved page's
// mention read through /v1 and written back with a word added, or through
// MCP update_content, left the person in the matching list with no name and
// no email). Such a write keeps, on each mention of someone kept, the record
// the page's text held for them before the change: in the blocks it writes
// or takes away, or else anywhere in the page, as the write may hold only a
// mention the page holds already (notion_mention_held.go) — read block by
// block only when the page's text may mention them at all.

// graphTextKeptPersonKeys are the records a kept person's mention holds.
var graphTextKeptPersonKeys = []string{notionKeptNotionPersonKey, notionKeptLeafenPersonKey}

// graphTextKeptPeople are the records a page's text holds, before a change,
// of the kept people the change's runs mention, by the ID each mention keeps
// them by; nil when it mentions none.
func graphTextKeptPeople(
	app core.App, document *crdt.Doc, pageID string, updates []graphTextUpdate, deletedBlockIDs []string,
) map[string]crdt.Attributes {
	wanted := map[string]bool{}
	for _, update := range updates {
		for _, span := range update.Spans {
			if span.Mention == "person" && validImportedPeopleSourceID(span.UserID) {
				wanted[span.UserID] = true
			}
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	kept := map[string]crdt.Attributes{}
	read := map[string]bool{}
	look := func(blockIDs []string) {
		for _, blockID := range blockIDs {
			if read[blockID] || len(kept) == len(wanted) {
				continue
			}
			read[blockID] = true
			for _, delta := range document.GetText(ygoBlockTextRootPrefix + blockID).ToDelta() {
				userID, _ := delta.Attributes["userId"].(string)
				if !wanted[userID] || kept[userID] != nil {
					continue
				}
				record := crdt.Attributes{}
				for _, key := range graphTextKeptPersonKeys {
					if value, held := delta.Attributes[key]; held && value != nil {
						record[key] = value
					}
				}
				if len(record) > 0 {
					kept[userID] = record
				}
			}
		}
	}
	written := make([]string, 0, len(updates))
	for _, update := range updates {
		written = append(written, update.BlockID)
	}
	look(written)
	look(deletedBlockIDs)
	if len(kept) < len(wanted) && graphTextKeptPeopleElsewhere(app, pageID, wanted, kept) {
		others := []string{}
		// dropped read: a page's other blocks are read for a record only; unread, the mention is written without it
		_ = app.DB().NewQuery(`SELECT [[id]] FROM {{leafen_blocks}} WHERE [[page_id]] = {:pageId}`).
			Bind(dbx.Params{"pageId": pageID}).Column(&others)
		look(others)
	}
	return kept
}

// graphTextKeptPeopleElsewhere says whether the page's text may hold a
// mention of someone wanted it has no record for yet: its document's bytes
// hold their ID (page_text_document_bytes.go). A page that doesn't mention
// them isn't read block by block for nothing.
func graphTextKeptPeopleElsewhere(app core.App, pageID string, wanted map[string]bool, kept map[string]crdt.Attributes) bool {
	parts, err := pageTextDocumentBytes(app, pageID, false)
	// dropped read: the bytes only spare reading the blocks; unread, the blocks are read as before
	if err != nil {
		return true
	}
	for userID := range wanted {
		if kept[userID] == nil && partsHold(parts, []byte(userID)) {
			return true
		}
	}
	return false
}

// graphTextWithKeptPeople gives a run that mentions someone kept the record
// the page held for them.
func graphTextWithKeptPeople(attributes crdt.Attributes, kept map[string]crdt.Attributes) {
	if attributes == nil || len(kept) == 0 {
		return
	}
	userID, _ := attributes["userId"].(string)
	if mention, _ := attributes["mention"].(string); mention == "person" && kept[userID] != nil {
		maps.Copy(attributes, kept[userID])
	}
}

// graphTextCopiedDeltas are, for a change that copies blocks' text, each
// copy's source text, read before the change: reading a text takes the
// document's lock, which Transact holds for its callback (YText.ToDelta),
// so a read inside it waits on itself for good.
func graphTextCopiedDeltas(document *crdt.Doc, updates []graphTextUpdate, sourceTextCopies []map[string]string) map[string][]crdt.Delta {
	copied := map[string][]crdt.Delta{}
	if len(sourceTextCopies) != 1 {
		return copied
	}
	for _, update := range updates {
		if source := sourceTextCopies[0][update.BlockID]; source != "" {
			copied[update.BlockID] = document.GetText(ygoBlockTextRootPrefix + source).ToDelta()
		}
	}
	return copied
}
