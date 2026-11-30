package app

import (
	"encoding/json"
	"strings"
)

// A query reads a title or text cell as the cell shows it: a person mention
// in it by the person's name now, which follows the person's renames as the
// mention's chip does (person_mention_names.go), not by the name it was
// written with — its filters, search and sorts, and the formulas and
// rollups it computes (rowAsRead), as the search index already reads it. A
// formula's prop("Note") of "Ask @Bo now" read "Ask @Bo now" after Bo was
// renamed Bora while the cell showed "@Bora". A person the workspace
// doesn't know keeps the words written, as the chip does.

// mentionsNow is a title or text cell with each person mention by the
// person's name now, in its value and its spans, and whether it changed.
func (people *databaseFormulaPeople) mentionsNow(value graphRowValue) (graphRowValue, bool) {
	ids := []string{}
	for _, span := range value.Spans {
		if span.Mention == "person" && strings.TrimSpace(span.UserID) != "" {
			ids = append(ids, span.UserID)
		}
	}
	if len(ids) == 0 || people == nil || people.app == nil || people.workspaceID == "" ||
		len(value.Value) == 0 || value.Value[0] != '"' {
		return value, false
	}
	if people.mentioned == nil {
		people.mentioned = map[string]string{}
	}
	missing := []string{}
	for _, id := range ids {
		if _, known := people.mentioned[id]; !known {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		names, err := personMentionNames(people.app, people.workspaceID, missing)
		// dropped read: a mentioned person's name as a query reads it; unread, the words written stand this time
		if err != nil {
			return value, false
		}
		for _, id := range missing {
			people.mentioned[id] = names[id]
		}
	}
	spans := make([]graphTextSpan, len(value.Spans))
	var words strings.Builder
	changed := false
	for index, span := range value.Spans {
		if span.Mention == "person" {
			now := personMentionText(people.mentioned, span.UserID, span.Text)
			changed = changed || now != span.Text
			span.Text = now
		}
		spans[index] = span
		words.WriteString(span.Text)
	}
	if !changed {
		return value, false
	}
	encoded, err := json.Marshal(words.String())
	if err != nil {
		return value, false
	}
	return graphRowValue{Type: value.Type, Value: encoded, Spans: spans}, true
}
