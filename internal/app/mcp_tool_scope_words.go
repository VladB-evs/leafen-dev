package app

import (
	"fmt"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// What a connection is offered is one rule, which tools/list and
// notion-get-tool-access both read (2026-12-02: with an organization's key
// policy at content, get-tool-access called create_view, create_database,
// update_view, update_data_source and update_sidebar_tabs available, which
// the list left out and a call refused).

// mcpToolOffered says whether the connection is offered a tool: its scope
// reaches what the tool needs in one of its workspaces at least
// (widestScope), its page left it on, and, for one of Notion's tools Leafen
// doesn't have, its page lists those; refused is a server administration
// tool its routes' rule turns away (mcpToolRouteRefusal).
func mcpToolOffered(authority mcpAuthority, name string, refused bool) bool {
	return authority.widestScope(name) >= mcpToolScope(name) && mcpToolClosed(authority, name) == "" &&
		!mcpNotionOnlyToolHidden(authority, name) && !refused
}

// mcpToolScopeRefusal is why a tool needing a wider scope than the
// connection reaches is refused: where an organization's key policy holds
// it, that organization by name and what its policy lets keys do — and, for
// a call reaching workspaces of several organizations, that it is held to
// the strictest of their policies, and the workspace_id of each workspace
// whose own lets the tool — before the way to more its kind has
// (mcpConnectionWiden).
func mcpToolScopeRefusal(app core.App, authority mcpAuthority, tool string, required userKeyScope) string {
	words := fmt.Sprintf("%s needs the %s scope and this connection reaches %s here.",
		tool, userKeyScopeNames[required], userKeyScopeNames[authority.Scope])
	holding, organizations := mcpKeyPoliciesHolding(app, authority.WorkspaceIDs, required)
	if len(holding) == 0 {
		return words + " " + mcpConnectionWiden(authority)
	}
	words += fmt.Sprintf(" The key policy of %s lets keys do %s at most; an administrator there sets it.",
		strings.Join(holding, ", "), userKeyScopeNames[authority.Scope])
	if organizations > 1 && !mcpToolHeldInItsWorkspace(tool) {
		words += " A connection reaching workspaces of several organizations is held to the strictest of their policies in its person's own and the server's tools."
	} else if organizations > 1 {
		words += " A call naming none of this connection's workspaces is held to the strictest policy of their organizations; " +
			"one workspace_id holds to a workspace, to that workspace's organization's alone."
		if letting := mcpScopeWorkspacesLetting(authority, tool, required); len(letting) > 0 {
			words += " With workspace_id, " + tool + " works in: " + strings.Join(letting, ", ") + "."
		}
	}
	return words
}

// mcpKeyPoliciesHolding are the names of the organizations of the
// workspaces whose key policy lets keys do less than required, and how many
// organizations those workspaces are of.
func mcpKeyPoliciesHolding(app core.App, workspaceIDs []string, required userKeyScope) ([]string, int) {
	holding := []string{}
	seen := map[string]bool{}
	for _, workspaceID := range workspaceIDs {
		organization := struct {
			ID   string `db:"id"`
			Name string `db:"name"`
		}{}
		// dropped read: a refusal's words only; unread, it says the connection's scope alone
		if app.DB().NewQuery(`SELECT [[organization]].[[id]], [[organization]].[[name]] FROM {{leafen_workspaces}} [[workspace]]
			JOIN {{`+organizationsCollection+`}} [[organization]] ON [[organization]].[[id]]=[[workspace]].[[organization]]
			WHERE [[workspace]].[[id]]={:id}`).Bind(dbx.Params{"id": workspaceID}).One(&organization) != nil || seen[organization.ID] {
			continue
		}
		seen[organization.ID] = true
		policy, err := loadOrganizationUserKeyPolicy(app, organization.ID)
		// dropped read: a refusal's words only; unread, the organization isn't named
		if limit, ok := parseUserKeyScope(policy.MaxScope); err == nil && ok && limit < required {
			name := "“" + appOneLine(organization.Name, 60) + "”"
			if strings.TrimSpace(organization.Name) == "" {
				name = "the organization of workspace " + workspaceID
			}
			holding = append(holding, name)
		}
	}
	slices.Sort(holding)
	return holding, len(seen)
}
