package app

import (
	"encoding/json"
	"slices"
	"strings"
)

// A thread holding only a reaction is headed by whoever reacts on it now, who
// may have written nothing on the page. A comment list names them beside its
// authors, since a guest's app can't look another guest up itself.

// withReactionThreadPeople adds to a comment list's actors those who react on
// its reaction-only threads, as many as the list's profiles hold.
func withReactionThreadPeople(actorIDs []string, records []commentRecord) []string {
	for _, record := range records {
		if !isReactionOnlyThread(record) {
			continue
		}
		for _, reaction := range record.Reactions {
			for _, userID := range reaction.UserIDs {
				if len(actorIDs) < commentNotificationInboxMaxSize && !slices.Contains(actorIDs, userID) {
					actorIDs = append(actorIDs, userID)
				}
			}
		}
	}
	return actorIDs
}

// isReactionOnlyThread reports a thread begun by a reaction to words, as the
// app reads it: its first comment has no words, mention, file or suggestion.
func isReactionOnlyThread(record commentRecord) bool {
	if record.ParentID != "" || record.BlockID == "" || len(record.Reactions) == 0 {
		return false
	}
	var body struct {
		Rich          []commentSpanShape `json:"rich"`
		Text          string             `json:"text"`
		AttachmentIDs []string           `json:"attachmentIds"`
		Suggestion    json.RawMessage    `json:"suggestion"`
	}
	if json.Unmarshal(record.Body, &body) != nil || len(body.AttachmentIDs) > 0 || len(body.Suggestion) > 0 {
		return false
	}
	if body.Rich == nil {
		return strings.TrimSpace(body.Text) == ""
	}
	return !slices.ContainsFunc(body.Rich, func(span commentSpanShape) bool {
		return strings.TrimSpace(span.Text) != "" || span.Mention != ""
	})
}
