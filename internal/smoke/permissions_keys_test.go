package smoke

import (
	"context"
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// What the walk's member allowed their agent: its key, the connection it
// is, and the page the walk shares with the member for it.
type memberAgent struct {
	key, connectionID, mcpURL string
	page                      string
}

// connectAgent connects an agent for the person as an agent on another
// computer does: it asks with its name and no key, the person allows its
// code while signed in, and its next poll takes its key.
func (r *realm) connectAgent(t *testing.T, person accessPerson, name string) memberAgent {
	t.Helper()
	s := r.site
	var asked struct {
		DeviceCode string `json:"device_code"`
		UserCode   string `json:"user_code"`
	}
	s.call(t, "", http.MethodPost, "/mcp/device-connections", map[string]any{"name": name}).
		want(t, "the agent asking to connect", "", http.StatusOK, http.StatusCreated).into(t, &asked)
	poll := map[string]any{"device_code": asked.DeviceCode}
	if answer := s.call(t, "", http.MethodPost, "/mcp/device-connections/token", poll); answer.ok() {
		t.Fatalf("the agent took a key before its person allowed it: %s", answer)
	}
	s.call(t, person.token, http.MethodPost, "/mcp/device-connections/decide", map[string]any{"code": asked.UserCode, "allow": true}).
		want(t, person.name+" allowing the agent", "", http.StatusNoContent, http.StatusOK)
	var token struct {
		AccessToken  string   `json:"access_token"`
		MCPURL       string   `json:"mcp_url"`
		ConnectionID string   `json:"connection_id"`
		WorkspaceIDs []string `json:"workspace_ids"`
	}
	s.call(t, "", http.MethodPost, "/mcp/device-connections/token", poll).
		want(t, "the agent taking its key", "", http.StatusOK).into(t, &token)
	if token.AccessToken == "" || token.MCPURL != s.origin+mcpPath || len(token.WorkspaceIDs) != 1 || token.WorkspaceIDs[0] != r.workspaceID {
		t.Fatalf("the agent's key reaches %v at %q (a key given: %t)", token.WorkspaceIDs, token.MCPURL, token.AccessToken != "")
	}
	return memberAgent{key: token.AccessToken, connectionID: token.ConnectionID, mcpURL: token.MCPURL}
}

// A key does what its person may and no more: it reads the page shared with
// them only as its role says, nothing of the owner's, none of the server's
// administration, and none of what only the person does signed in.
func (r *realm) agentKeyIsItsPersons(t *testing.T) {
	s := r.site
	agent := r.connectAgent(t, r.member, "Member's agent")
	agent.page = r.newPage(t, r.owner, "Page for the member's agent", "")
	r.share(t, r.owner, agent.page, map[string]any{"action": "grant_permission", "principalType": "user", "principalId": r.member.id, "role": "view"})
	r.connected = agent

	s.call(t, agent.key, http.MethodGet, "/pages/"+agent.page, nil).want(t, "the key reading the shared page", "", http.StatusOK)
	keyed := accessPerson{name: "the member's key", token: agent.key}
	r.writeText(t, keyed, agent.page, "The agent's text.").want(t, "the key writing past the view role", "LEAFEN_PERMISSION_DENIED", http.StatusForbidden)
	for _, page := range []string{r.privatePage, r.guestPage} {
		s.call(t, agent.key, http.MethodGet, "/pages/"+page, nil).want(t, "the key reading a page not its person's", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)
	}
	for _, path := range []string{"/admin/accounts", "/admin/settings"} {
		if answer := s.call(t, agent.key, http.MethodGet, path, nil); answer.ok() {
			t.Fatalf("the key read the server's administration at %s: %s", path, answer)
		}
	}
	s.call(t, agent.key, http.MethodPost, "/account/device-codes", map[string]any{}).
		want(t, "the key making a code that signs a device in", "LEAFEN_USER_KEY_CLOSED", http.StatusForbidden)
	// What its person may not do is refused before any confirmation an
	// agent gives for members and sharing is asked for.
	s.call(t, agent.key, http.MethodPut, "/workspaces/"+r.workspaceID+"/members/"+r.away.id, map[string]any{"role": "member"}).
		want(t, "the key adding a member", "LEAFEN_PERMISSION_DENIED", http.StatusForbidden)
	revision := r.shareState(t, r.owner, agent.page).Revision
	s.call(t, agent.key, http.MethodPost, "/pages/"+agent.page+"/public-mutations", map[string]any{
		"requestId": accessRequestID("key-share"), "expectedRevision": revision, "action": "set_web_sharing", "enabled": true,
	}).want(t, "the key publishing a page its person only views", "LEAFEN_PUBLIC_MUTATION_NOT_FOUND", http.StatusNotFound)
	if r.shareState(t, r.owner, agent.page).WebSharingEnabled {
		t.Fatal("the page's web link is on after the key tried")
	}
}

// mcpRead calls leafen_fetch for a page through the key's MCP connection
// and answers the page's title, or the refusal's words when it refused.
func mcpRead(t *testing.T, session *mcp.ClientSession, pageID string) (string, bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), requestWait)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "leafen_fetch", Arguments: map[string]any{"id": pageID}})
	if err != nil {
		return err.Error(), false
	}
	if result.IsError {
		return toolText(result), false
	}
	page, ok := result.StructuredContent.(map[string]any)
	if !ok {
		return toolText(result), false
	}
	title, _ := page["title"].(string)
	return title, true
}

// Through MCP the same key reads the same and no more.
func (r *realm) mcpConnectionIsItsPersons(t *testing.T) {
	agent := r.connected
	session := connectMCP(t, agent.mcpURL, agent.key)
	if title, read := mcpRead(t, session, agent.page); !read || title != "Page for the member's agent" {
		t.Fatalf("leafen_fetch of the page shared with the key's person answered %q (read: %t)", title, read)
	}
	for _, page := range []string{r.privatePage, r.guestPage, r.teamPage} {
		if said, read := mcpRead(t, session, page); read {
			t.Fatalf("leafen_fetch read a page not its person's: %q", said)
		}
	}
}

// The key follows its person: a share taken from them is taken from it, and
// the connection the person ends takes its key with it.
func (r *realm) keyLosesWhatItsPersonLoses(t *testing.T) {
	s := r.site
	agent := r.connected
	for _, each := range r.shareState(t, r.owner, agent.page).Permissions {
		if each.PrincipalID == r.member.id {
			r.share(t, r.owner, agent.page, map[string]any{"action": "remove_permission", "permissionId": each.ID})
		}
	}
	s.call(t, agent.key, http.MethodGet, "/pages/"+agent.page, nil).
		want(t, "the key reading after its person's share was taken back", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)
	if said, read := mcpRead(t, connectMCP(t, agent.mcpURL, agent.key), agent.page); read {
		t.Fatalf("leafen_fetch read the page after its person's share was taken back: %q", said)
	}
	s.call(t, r.member.token, http.MethodDelete, "/mcp/connections/"+agent.connectionID, nil).
		want(t, "the member ending the connection", "", http.StatusNoContent, http.StatusOK)
	s.call(t, agent.key, http.MethodGet, "/bootstrap", nil).want(t, "the ended connection's key", "", http.StatusUnauthorized)
}
