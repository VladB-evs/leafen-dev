package app

import (
	"fmt"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// get-comments lists a page's open discussions, as Notion's does, and leaves
// out the resolved ones and those left on words since taken out of the page
// (mcp_discussion_places.go). An agent whose person had a notice of a comment
// on the page looked for it there and didn't find it, with no word of why
// (2026-11-29: a suggested edit its maker withdrew, which resolves its
// thread). Its answer says so in left_out, Leafen's own: how many it leaves
// out of each kind, and how each is read — include_resolved lists the
// resolved, and a discussion's ID reads any. Those left on words taken out
// are named by their IDs, which nothing else in the answer gives: an agent
// asked to go over a page's review comments missed one whose words a
// colleague had rewritten (2026-12-02). An answer names mcpLeftOutNamed of
// them, and where more are, the start_cursor that names the next ones
// ("left_out:" and how many come before them), its answer listing no
// discussion: from the sixth, none could be reached (2026-12-02).

// mcpCommentsLeftOut says which of a page's discussions a list wanted
// leaves out, "" for none: places are where the wanted ones stand.
func mcpCommentsLeftOut(
	app core.App, target mcpCommentTargetAuthorization, records []commentRecord,
	wanted func(commentRecord) bool, places mcpDiscussionPlaces, from int,
) string {
	gone, resolved := []commentRecord{}, []commentRecord{}
	for _, root := range records {
		switch {
		case root.ParentID != "":
		case wanted(root):
			if !places.listed(root) {
				gone = append(gone, root)
			}
		case root.Resolved:
			resolved = append(resolved, root)
		}
	}
	// A resolved one whose words are gone isn't listed with include_resolved either.
	if len(resolved) > 0 {
		shown := mcpPlaceDiscussions(app, target.Authorization.Target.ID, resolved).kept(append([]commentRecord(nil), resolved...), false)
		kept := make(map[string]bool, len(shown))
		for _, root := range shown {
			kept[root.ID] = true
		}
		for _, root := range resolved {
			if !kept[root.ID] {
				gone = append(gone, root)
			}
		}
		resolved = shown
	}
	from = min(from, len(gone))
	end := min(len(gone), from+mcpLeftOutNamed)
	named := make([]string, 0, end-from)
	for _, root := range gone[from:end] {
		named = append(named, mcpDiscussionID(app, root.WorkspaceID, target.PageID, root.BlockID, root.ID))
	}
	return mcpCommentsLeftOutWords(len(resolved), len(gone), named, from)
}

// mcpLeftOutCursorPrefix starts the start_cursor that names more of the
// discussions left on words taken out, before how many come before them.
const mcpLeftOutCursorPrefix = "left_out:"

// mcpLeftOutCursor reads such a start_cursor: how many come before those it
// names, and whether it is one.
func mcpLeftOutCursor(cursor string) (int, bool, error) {
	rest, found := strings.CutPrefix(strings.TrimSpace(cursor), mcpLeftOutCursorPrefix)
	if !found {
		return 0, false, nil
	}
	from, err := strconv.Atoi(rest)
	if err != nil || from < 0 {
		return 0, true, mcpInvalid("start_cursor is the one left_out gave, as \"left_out:5\"")
	}
	return from, true, nil
}

// mcpLeftOutNamed is how many discussions left on words taken out left_out
// names; mcpDiscussionAddressLongest is how long each address may be, a page,
// a block and a discussion of UUIDs (mcpDiscussionAddress), for the answer's
// length (mcp_tool_comments_window.go).
const (
	mcpLeftOutNamed             = 5
	mcpDiscussionAddressLongest = len("discussion://") + 3*36 + 2
)

// mcpCommentsLeftOutWords words what a list leaves out: named are the IDs
// of those left on words taken out after the first from of them.
func mcpCommentsLeftOutWords(resolved, gone int, named []string, from int) string {
	parts := []string{}
	if resolved > 0 {
		parts = append(parts, mcpCountedDiscussions(resolved, "resolved discussion")+", which include_resolved lists")
	}
	if gone > 0 {
		words := mcpCountedDiscussions(gone, "discussion") + " left on words since taken out of the page, " +
			"each still read by its discussion_id"
		if len(named) > 0 {
			if from > 0 {
				words += fmt.Sprintf(", after the first %d", from)
			}
			words += ": " + strings.Join(named, ", ")
			if more := gone - from - len(named); more > 0 {
				words += fmt.Sprintf(" and %d more, which the same call with start_cursor %q names", more, mcpLeftOutCursorPrefix+strconv.Itoa(from+len(named)))
			}
		} else {
			words += " (leafen_inbox_item gives a notice's)"
		}
		parts = append(parts, words)
	}
	if len(parts) == 0 {
		return ""
	}
	return "Not listed: " + strings.Join(parts, "; ") + "."
}

func mcpCountedDiscussions(count int, kind string) string {
	if count == 1 {
		return "1 " + kind
	}
	return fmt.Sprintf("%d %ss", count, kind)
}
