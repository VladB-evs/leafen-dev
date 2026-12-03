package app

import (
	"encoding/json"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A discussion on words whose block a line join took away — the line it was
// left on joined into the line above, the block gone and its words, marked,
// standing in the joined line now — is told by Notion's public API apart from
// one whose block was deleted outright (seen 2026-12-02 through the API, two
// synthetic pages, each a discussion with a reply on a word of the second
// line joined into the first with Backspace at its start, and on the second
// page a discussion on another line whose block the API deleted):
//
//   - the joined line's list gives it, every comment of it, its parent still
//     the block it was left on, original_content_deleted true and its words
//     left out (rich_text []), and so does a read of each comment by its ID;
//   - neither the page's list nor the list of the block it was left on gives
//     it;
//   - one whose block was deleted outright, its words gone with it, stays
//     as before: in the page's list with its words, in its block's list
//     without them, its own read with them.
//
// The screen's list keeps its own judgment (comment_original_gone.go): there
// the discussion stands by the joined line, its words not lost.

// joinedAway is whether the discussion a comment is in was left on words
// whose block is gone while its mark stands in a block of the page now.
func (originals *notionCommentOriginals) joinedAway(app core.App, row storedComment) (bool, error) {
	if row.BlockID == "" || row.NotionDiscussionID == "" {
		return false, nil
	}
	key := row.WorkspaceID + "/" + row.TargetKind + "/" + row.TargetID + "/" + row.NotionDiscussionID
	if told, known := originals.joined[key]; known {
		return told, nil
	}
	joined, err := originals.rootJoinedAway(app, row)
	if err != nil {
		return false, err
	}
	if originals.joined == nil {
		originals.joined = map[string]bool{}
	}
	originals.joined[key] = joined
	return joined, nil
}

func (originals *notionCommentOriginals) rootJoinedAway(app core.App, row storedComment) (bool, error) {
	root := row
	if row.ParentID != "" {
		found := []storedComment{}
		if err := app.DB().NewQuery(`
			SELECT [[id]],[[target_id]],[[block_id]],[[body_json]] FROM {{leafen_comments}}
			WHERE [[workspace_id]]={:workspaceId} AND [[notion_discussion_id]]={:discussionId}
				AND [[target_kind]]={:targetKind} AND [[target_id]]={:targetId} AND [[parent_id]]=''
			LIMIT 1
		`).Bind(dbx.Params{
			"workspaceId": row.WorkspaceID, "discussionId": row.NotionDiscussionID,
			"targetKind": row.TargetKind, "targetId": row.TargetID,
		}).All(&found); err != nil || len(found) == 0 {
			return false, err
		}
		root = found[0]
	}
	anchor := commentQuoteAnchor{}
	if root.BlockID == "" || json.Unmarshal([]byte(root.BodyJSON), &anchor) != nil || !anchor.onWords() {
		return false, nil
	}
	// A suggested edit marks its words its own way and settles there.
	if body := (suggestionThreadBody{}); json.Unmarshal([]byte(root.BodyJSON), &body) == nil && body.Suggestion.Kind != "" {
		return false, nil
	}
	stands := 0
	if err := app.DB().NewQuery(`
		SELECT COUNT(*) FROM {{leafen_blocks}} WHERE [[id]]={:id} AND ` + blockStandsSQL("") + `
	`).Bind(dbx.Params{"id": root.BlockID}).Row(&stands); err != nil || stands > 0 {
		return false, err
	}
	marked, err := originals.threadsMarked(app, root.TargetID)
	if err != nil {
		return false, err
	}
	return marked[root.ID], nil
}

// threadsMarked are the discussions, by their first comments' IDs, whose
// marks stand in the text of a page's or a database page's (room) standing
// blocks, as its open room holds the text; read once for the answer.
func (originals *notionCommentOriginals) threadsMarked(app core.App, room string) (map[string]bool, error) {
	if marked, known := originals.marks[room]; known {
		return marked, nil
	}
	document, err := originals.text(app, room)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	if err := app.DB().NewQuery(`
		SELECT [[id]] FROM {{leafen_blocks}} INDEXED BY [[idx_leafen_blocks_search_projection]]
		WHERE [[page_id]]={:pageId} AND ` + blockStandsSQL("") + `
	`).Bind(dbx.Params{"pageId": room}).Column(&ids); err != nil {
		return nil, err
	}
	marked := map[string]bool{}
	for _, id := range ids {
		for _, part := range document.GetText(ygoBlockTextRootPrefix + id).ToDelta() {
			listed, _ := part.Attributes["commentId"].(string)
			for _, thread := range strings.Fields(listed) {
				marked[thread] = true
			}
		}
	}
	if originals.marks == nil {
		originals.marks = map[string]map[string]bool{}
	}
	originals.marks[room] = marked
	return marked, nil
}

// withholdJoinedWords leaves out the words of a comment, as a list or a
// read by its ID gives it, whose discussion a line join took away.
func (originals *notionCommentOriginals) withholdJoinedWords(app core.App, row storedComment, comment *notionComment) error {
	joined, err := originals.joinedAway(app, row)
	if joined {
		comment.RichText = []map[string]any{}
	}
	return err
}
