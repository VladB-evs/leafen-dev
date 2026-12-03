package app

// The person a workspace's owner adds by their account — POST …/members
// with a userId, PUT …/members/{userId} — is named in the question their
// person is asked, though the two share no workspace or organization yet:
// adding them shows their name in the workspace's People at once, and a
// question naming them by their account's ID told the person nothing of whom
// they let in (2026-12-02). Only where the server lets existing accounts be
// added, which is what such an add takes.

var mcpActionAddsMember = map[string]bool{
	"POST /workspaces/{workspaceId}/members":         true,
	"PUT /workspaces/{workspaceId}/members/{userId}": true,
}

// addsMember says the action adds a person to a workspace the person
// asked owns, as the server lets them.
func (namer *mcpActionNamer) addsMember(values [][2]string) bool {
	if !mcpActionAddsMember[namer.operation] {
		return false
	}
	workspaceID := ""
	for _, value := range values {
		if value[0] == "workspaceId" {
			workspaceID = value[1]
		}
	}
	// dropped read: names in the approval's words only; unread, the person goes unnamed
	if _, err := authorizeWorkspace(namer.app, namer.personID, workspaceID, permissionWorkspaceOwner); err != nil || workspaceID == "" {
		return false
	}
	policy, err := loadWorkspaceMemberAddPolicy(namer.app)
	return err == nil && policy == administratorMemberAddPolicyEnabled // dropped read: as above
}
