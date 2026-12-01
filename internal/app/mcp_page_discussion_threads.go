package app

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// get-comments and fetch read the threads left on a page itself as the one
// discussion of the page's own it is (comment_page_discussion.go), as
// Notion's MCP writes it (seen 2026-12-01, twice): one <discussion
// context="page"> of all their comments in the order they were written, a
// reply naming in reply-to-comment-id the comment it answers — a reply in a
// discussion on a block or on words names none —, resolved only once every
// thread is, and listed whole while one is open. set-discussion-resolved
// given its name resolves or reopens each thread.

// mcpPageThreads are a page's comments as get-comments and fetch read them:
// the threads left on the page itself made one, its oldest first comment
// standing for it — resolved when all are — and the others' comments its
// replies; answers names the comment each comment of it answers, by ID.
type mcpPageThreads struct {
	records []commentRecord
	answers map[string]string
}

// groupMCPPageThreads reads a page's comments as mcpPageThreads, leaving
// those of other discussions as they are.
func groupMCPPageThreads(records []commentRecord) mcpPageThreads {
	grouped := append([]commentRecord(nil), records...)
	threads := mcpPageThreads{records: grouped, answers: map[string]string{}}
	byID := make(map[string]int, len(grouped))
	lead, resolved := -1, true
	for index, record := range grouped {
		byID[record.ID] = index
		if record.ParentID != "" || !commentOnPageItself(record.BlockID, record.Body) {
			continue
		}
		resolved = resolved && record.Resolved
		if lead < 0 || record.CreatedAt < grouped[lead].CreatedAt ||
			record.CreatedAt == grouped[lead].CreatedAt && record.ID < grouped[lead].ID {
			lead = index
		}
	}
	if lead < 0 {
		return threads
	}
	// Each comment's first one, found up its replies; -1 for one whose chain breaks.
	first := func(index int) int {
		for seen := 0; seen <= len(grouped); seen++ {
			parent, found := byID[grouped[index].ParentID]
			switch {
			case grouped[index].ParentID == "":
				return index
			case !found:
				return -1
			}
			index = parent
		}
		return -1
	}
	onPage := make([]int, 0, len(grouped))
	for index := range grouped {
		if root := first(index); root >= 0 && grouped[root].ParentID == "" && commentOnPageItself(grouped[root].BlockID, grouped[root].Body) {
			onPage = append(onPage, index)
		}
	}
	leadID := grouped[lead].ID
	for _, index := range onPage {
		if grouped[index].ParentID != "" {
			threads.answers[grouped[index].ID] = grouped[index].ParentID
		}
		if index != lead {
			grouped[index].ParentID = leadID
		}
	}
	grouped[lead].Resolved = resolved
	return threads
}

// resolveMCPPageDiscussion resolves or reopens a page's own discussion,
// each of its threads not so yet, as the comment's menu does one: allowed
// only when it is allowed for each (authorizeCommentMutation).
func resolveMCPPageDiscussion(
	app core.App, authority mcpAuthority, row storedComment, target mcpCommentTargetAuthorization, resolved bool,
) error {
	threads, err := pageDiscussionThreads(app, row.WorkspaceID, target.Authorization.Target, -1)
	if err != nil {
		return failedBecause(errMCPToolFailed, err)
	}
	changing := make([]storedComment, 0, len(threads))
	for _, thread := range threads {
		if thread.Resolved == resolved {
			continue
		}
		if authorizeCommentMutation(target.Authorization, authority.PrincipalID, thread.AuthorID) != nil {
			return mcpDenied("only the people who started this page's comments, or someone who can edit the page, resolve or reopen its discussion")
		}
		changing = append(changing, thread)
	}
	for _, thread := range changing {
		_, requestID := mcpCommentMutationIDs(authority)
		if _, err := updateCommentRecordForTarget(app, authority.PrincipalID, target.Authorization.Target, thread.ID,
			commentUpdateInput{RequestID: requestID, ExpectedRevision: thread.Revision, Resolved: &resolved},
			mcpCommentAuthorize(authority, target)); err != nil {
			return mcpCommentError(err)
		}
	}
	return nil
}

// mcpCommentPageDiscussion is the name of the page's own discussion a
// comment is in, false for a comment of another discussion.
func mcpCommentPageDiscussion(app core.App, row storedComment) (string, bool) {
	// dropped read: unread, the comment's discussion goes by its thread's own ID
	if onPage, err := commentThreadOnPage(app, row); err != nil || !onPage {
		return "", false
	}
	// dropped write: unmade, the comment's discussion goes by its thread's own ID
	name, err := pageDiscussionName(app, row.WorkspaceID, row.TargetKind, row.TargetID)
	return name, err == nil
}
