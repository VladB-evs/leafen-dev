package app

import (
	"encoding/json"

	"github.com/reearth/ygo/crdt"
)

// A database page's body and a template's cross an archive, and a row's
// copy, as spans (graphTextSpan): a run's words and formatting, without the
// record a mention of someone kept holds beside them (their name and email,
// graph_text_kept_people.go). A workspace move left the mentions in its
// database pages' bodies without it, the people matching list naming no one
// for them, while a page's mentions kept theirs (2026-12-02). So an archive's
// spans carry, on each mention of someone kept, the record the text holds,
// and a body written from spans gives each such mention the record carried
// for them: by the archive (where a move's first pairing adds it,
// workspace_import_archive_people.go), or by the text a copy is made from.

// graphTextBlockKeptPeople is the record a block's text holds for each kept
// person it mentions, by the ID the mention keeps them by; nil for none.
func graphTextBlockKeptPeople(document *crdt.Doc, blockID string) map[string]crdt.Attributes {
	var kept map[string]crdt.Attributes
	for _, delta := range document.GetText(ygoBlockTextRootPrefix + blockID).ToDelta() {
		userID, _ := delta.Attributes["userId"].(string)
		if !validImportedPeopleSourceID(userID) {
			continue
		}
		record := crdt.Attributes{}
		for _, key := range graphTextKeptPersonKeys {
			if value, held := delta.Attributes[key]; held && value != nil {
				record[key] = value
			}
		}
		if len(record) > 0 {
			if kept == nil {
				kept = map[string]crdt.Attributes{}
			}
			kept[userID] = record
		}
	}
	return kept
}

// graphTextSpansWithKeptPeople are spans as an archive writes them: each
// mention of someone kept with the record held for them.
func graphTextSpansWithKeptPeople(spans []graphTextSpan, kept map[string]crdt.Attributes) any {
	if len(kept) == 0 {
		return spans
	}
	written := make([]any, 0, len(spans))
	for _, span := range spans {
		record := kept[span.UserID]
		if span.Mention != "person" || record == nil {
			written = append(written, span)
			continue
		}
		value := map[string]any{}
		// A span is a plain struct, which always encodes and decodes.
		encoded, _ := json.Marshal(span)
		_ = json.Unmarshal(encoded, &value)
		for key, held := range record {
			value[key] = held
		}
		written = append(written, value)
	}
	return written
}

// graphTextSpansKeptPeople reads the records an archive's spans carry for
// the kept people they mention, by the ID each mention keeps them by.
func graphTextSpansKeptPeople(spans any) map[string]crdt.Attributes {
	list, _ := spans.([]any)
	var kept map[string]crdt.Attributes
	for _, item := range list {
		span, _ := item.(map[string]any)
		userID, _ := span["userId"].(string)
		if mention, _ := span["mention"].(string); mention != "person" || !validImportedPeopleSourceID(userID) {
			continue
		}
		record := crdt.Attributes{}
		for _, key := range graphTextKeptPersonKeys {
			if value, held := span[key].(map[string]any); held {
				record[key] = value
			}
		}
		if len(record) > 0 {
			if kept == nil {
				kept = map[string]crdt.Attributes{}
			}
			kept[userID] = record
		}
	}
	return kept
}

// replaceGraphBlockText writes a block's text anew from spans, each mention
// of someone kept with the record kept for them (kept may be nil).
func replaceGraphBlockText(document *crdt.Doc, blockID string, spans []graphTextSpan, kept map[string]crdt.Attributes) {
	text := document.GetText(ygoBlockTextRootPrefix + blockID)
	document.Transact(func(transaction *crdt.Transaction) {
		if text.Len() > 0 {
			text.Delete(transaction, 0, text.Len())
		}
		insertGraphTextSpans(transaction, text, spans, kept)
	})
}
