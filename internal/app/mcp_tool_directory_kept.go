package app

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A Notion person or integration a move kept by name, matched to no member,
// reads in a person value by the ID their imported record holds,
// user://notion-user:<their Notion ID> (mcpDatabasePropertyParts), and
// notion-get-users answers that ID with the name Notion gave them, as the
// screen shows them: a person, or an integration as a bot (2026-12-01: an
// agent read such a person as an empty user:// and couldn't tell who it was).
// They are no one's account, so the directory's list leaves them out.

// mcpKeptNotionUser is notion-get-users' answer for a kept Notion person's
// ID: them, or none when the workspace keeps no one by it.
func mcpKeptNotionUser(app core.App, workspaceID, id string) (*mcp.CallToolResult, notionMCPGetUsersOutput, error) {
	people, err := lookupNotionImportedPeople(app, workspaceID, []string{id})
	if err != nil {
		return nil, notionMCPGetUsersOutput{}, failedBecause(errMCPToolFailed, err)
	}
	results := []map[string]any{}
	for _, person := range people {
		user := map[string]any{"object": "user", "id": person.UserID, "type": "person", "name": person.DisplayName, "avatar_url": nil, "person": map[string]any{}}
		if person.Bot {
			user["type"], user["bot"] = "bot", map[string]any{}
			delete(user, "person")
		}
		results = append(results, user)
	}
	return nil, notionMCPGetUsersOutput{Object: "list", Results: results, HasMore: false, Type: "user", User: map[string]any{}}, nil
}
