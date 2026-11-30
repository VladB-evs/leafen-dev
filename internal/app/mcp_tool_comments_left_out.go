package app

import (
	"fmt"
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
// resolved, and a discussion's ID reads any (leafen_inbox_item names a
// notice's).

// mcpCommentsLeftOut says which of a page's discussions a list wanted
// leaves out, "" for none: places are where the wanted ones stand.
func mcpCommentsLeftOut(
	app core.App, target mcpCommentTargetAuthorization, records []commentRecord,
	wanted func(commentRecord) bool, places mcpDiscussionPlaces,
) string {
	gone, resolved := 0, []commentRecord{}
	for _, root := range records {
		switch {
		case root.ParentID != "":
		case wanted(root):
			if !places.listed(root) {
				gone++
			}
		case root.Resolved:
			resolved = append(resolved, root)
		}
	}
	// A resolved one whose words are gone isn't listed with include_resolved either.
	if len(resolved) > 0 {
		shown := mcpPlaceDiscussions(app, target.Authorization.Target.ID, resolved).kept(append([]commentRecord(nil), resolved...), false)
		gone += len(resolved) - len(shown)
		resolved = shown
	}
	return mcpCommentsLeftOutWords(len(resolved), gone)
}

// mcpCommentsLeftOutWords words what a list leaves out.
func mcpCommentsLeftOutWords(resolved, gone int) string {
	parts := []string{}
	if resolved > 0 {
		parts = append(parts, mcpCountedDiscussions(resolved, "resolved discussion")+", which include_resolved lists")
	}
	if gone > 0 {
		parts = append(parts, mcpCountedDiscussions(gone, "discussion")+" left on words since taken out of the page, "+
			"each still read by its discussion_id (leafen_inbox_item gives a notice's)")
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
