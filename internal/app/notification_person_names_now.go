package app

import (
	"encoding/json"
	"sort"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A person mention in a notice's line reads "@" and the person's name now,
// as it does on the page and wherever the server writes text out
// (person_mention_names.go): someone who renames themselves reads their new
// name in the mentions sent to them before, in the app's inbox and in an
// agent's, as the comment itself on the page shows it (a member who fixed a
// mistyped display name kept reading the old one in every earlier mention's
// line). The words it was sent with stand for a person who is no longer the
// workspace's or has no name; a notice's email and push went out with them.

// noticePersonNamesNow puts each person mention in the notices' lines in the
// person's name now, each workspace's people read once.
func noticePersonNamesNow(app core.App, notices []noticeNow) {
	byWorkspace := map[string][]int{}
	for index, notice := range notices {
		if notice.Spans == nil || !strings.Contains(*notice.Spans, `"person"`) {
			continue
		}
		byWorkspace[notice.WorkspaceID] = append(byWorkspace[notice.WorkspaceID], index)
	}
	for workspaceID, indexes := range byWorkspace {
		lines := make([][]graphTextSpan, len(indexes))
		people := []string{}
		for position, index := range indexes {
			if json.Unmarshal([]byte(*notices[index].Spans), &lines[position]) != nil {
				lines[position] = nil
				continue
			}
			for _, span := range lines[position] {
				if span.Mention == "person" && span.UserID != "" {
					people = append(people, span.UserID)
				}
			}
		}
		if workspaceID == "" || len(people) == 0 {
			continue
		}
		names, err := personMentionNames(app, workspaceID, people)
		// dropped read: words of a notice only; unread, its line names people as it was sent
		if err != nil {
			continue
		}
		for position, index := range indexes {
			if renamed := personMentionLineNow(lines[position], names); renamed != nil {
				if encoded, err := json.Marshal(lines[position]); err == nil {
					*notices[index].Spans = string(encoded)
					// The longest first, so a shorter name inside it doesn't break it.
					written := make([]string, 0, len(renamed))
					for words := range renamed {
						written = append(written, words)
					}
					sort.Slice(written, func(left, right int) bool { return len(written[left]) > len(written[right]) })
					for _, words := range written {
						*notices[index].Preview = strings.ReplaceAll(*notices[index].Preview, words, renamed[words])
					}
				}
			}
		}
	}
}

// personMentionLineNow names each person mention in a line by the person's
// name now, keeping its "@", and says which words it changed into which;
// nil when none changed.
func personMentionLineNow(spans []graphTextSpan, names map[string]string) map[string]string {
	var renamed map[string]string
	for index, span := range spans {
		name, known := names[span.UserID]
		if span.Mention != "person" || !known {
			continue
		}
		now := name
		if strings.HasPrefix(strings.TrimSpace(span.Text), "@") {
			now = "@" + name
		}
		if span.Text == now {
			continue
		}
		if renamed == nil {
			renamed = map[string]string{}
		}
		renamed[span.Text] = now
		spans[index].Text = now
	}
	return renamed
}
