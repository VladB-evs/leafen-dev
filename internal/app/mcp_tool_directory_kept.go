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
// A person a workspace moved from another Leafen server brought unpaired
// reads by their stand-in's ID, user://leafen-user:<their ID>, and is
// answered by the name the move kept, a person (2026-12-01: fetch named a
// stand-in's mention, and notion-get-users found no one by its ID). They
// are no one's account, so the directory's list leaves them out. The public
// API's GET /v1/users/{id} answers them the same (notion_public_kept_person_ids.go).

// mcpKeptNotionUser is notion-get-users' answer for a kept Notion person's
// ID: them, or none when the workspace keeps no one by it.
func mcpKeptNotionUser(app core.App, workspaceID, id string) (*mcp.CallToolResult, notionMCPGetUsersOutput, error) {
	people, err := lookupNotionImportedPeople(app, workspaceID, []string{id})
	if err != nil {
		return nil, notionMCPGetUsersOutput{}, failedBecause(errMCPToolFailed, err)
	}
	results := []map[string]any{}
	for _, person := range people {
		results = append(results, keptPersonUserObject(person))
	}
	return nil, notionMCPGetUsersOutput{Object: "list", Results: results, HasMore: false, Type: "user", User: map[string]any{}}, nil
}
