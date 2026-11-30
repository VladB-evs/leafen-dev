package app

import (
	"fmt"
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// mcpDiscussionID is a discussion's address, as Notion's names one: its
// page, the block it is on — the page's own ID for one on the page — and
// the discussion's own ID (mcpDiscussionKey).
func mcpDiscussionID(app core.App, workspaceID, pageID, blockID, rootID string) string {
	return mcpDiscussionAddress(pageID, blockID, mcpDiscussionKey(app, workspaceID, rootID))
}

// mcpDiscussionAddress is the address of a discussion by its own ID.
func mcpDiscussionAddress(pageID, blockID, key string) string {
	if blockID == "" {
		blockID = pageID
	}
	return fmt.Sprintf("discussion://%s/%s/%s", pageID, blockID, key)
}

// mcpDiscussionKey is a discussion's own ID, apart from its first comment's,
// as Notion's MCP gives one (seen 2026-11-13: create-comment's id and
// discussion_id differ): the ID Leafen's Notion API names it by, which each
// of its comments keeps — made from its first comment's ID, and kept when
// that comment is deleted and a reply takes over (comment_thread_handover.go).
func mcpDiscussionKey(app core.App, workspaceID, rootID string) string {
	kept := ""
	// dropped read: an id for the agent only; unread, the discussion goes by its root's own id
	if err := app.DB().NewQuery(`
		SELECT [[notion_discussion_id]] FROM {{leafen_comments}}
		WHERE [[id]]={:id} AND [[workspace_id]]={:workspaceId}
	`).Bind(dbx.Params{"id": rootID, "workspaceId": workspaceID}).Row(&kept); err == nil && kept != "" {
		return kept
	}
	key, err := notionRootCommentDiscussionID(workspaceID, rootID)
	if err != nil {
		return rootID
	}
	return key
}

// mcpDiscussionRootID is the first comment of the discussion an ID names
// in the connection's workspaces: a discussion's own ID read back, or a
// comment's ID as it is (addresses given before named a discussion by its
// first comment, and a reply may name any of its comments).
func mcpDiscussionRootID(app core.App, authority mcpAuthority, id string) string {
	if len(authority.WorkspaceIDs) == 0 {
		return id
	}
	workspaces := make([]any, 0, len(authority.WorkspaceIDs))
	for _, workspaceID := range authority.WorkspaceIDs {
		workspaces = append(workspaces, workspaceID)
	}
	rootID := ""
	// dropped read: unread, the id is told as no discussion here and the agent may ask again; nothing is changed
	if err := app.DB().Select("id").From("leafen_comments").
		Where(dbx.And(dbx.In("workspace_id", workspaces...), dbx.HashExp{"notion_discussion_id": id, "parent_id": ""})).
		OrderBy("created_at", "id").Limit(1).Row(&rootID); err != nil || rootID == "" {
		return id
	}
	return rootID
}

// parseMCPDiscussionID reads a discussion's address, or its bare ID, as its
// page, its block and its first comment (mcpDiscussionRootID).
func parseMCPDiscussionID(app core.App, authority mcpAuthority, raw string) (string, string, string, error) {
	pageID, blockID, id, err := parseMCPDiscussionAddress(raw)
	if err != nil {
		return "", "", "", err
	}
	return pageID, blockID, mcpDiscussionRootID(app, authority, id), nil
}

func parseMCPDiscussionAddress(raw string) (string, string, string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", "", mcpInvalid("discussion_id is a discussion://… address or ID, as notion-get-comments gives it")
	}
	if !strings.HasPrefix(raw, "discussion://") {
		if !validCommentIdentifier(raw) {
			return "", "", "", mcpInvalid("discussion_id is a discussion://… address or ID, as notion-get-comments gives it")
		}
		return "", "", raw, nil
	}
	parsed, err := url.Parse(raw)
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if err != nil || parsed.Host == "" || len(parts) != 2 ||
		!validCommentIdentifier(parts[1]) {
		return "", "", "", mcpInvalid("discussion_id is a discussion://… address or ID, as notion-get-comments gives it")
	}
	// "page" named the page's own in addresses given before.
	blockID := parts[0]
	if blockID == "page" || blockID == parsed.Host {
		blockID = ""
	}
	return parsed.Host, blockID, parts[1], nil
}
