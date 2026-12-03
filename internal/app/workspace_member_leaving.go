package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A person leaving a workspace, or taken out of it: what its log says, and
// who may not leave by themselves. The owner it names hands it on first
// (passWorkspaceFromLeavingOwner).

// recordWorkspaceMemberRemovalAudit puts a member taken out of a workspace on
// its organization's audit log, as Notion's "Member removed" (its help
// "Workspace audit log", read 2026-11-13): who took them out and whom. One
// who leaves by themselves is there as having left, which Notion's log has
// no line of its own for (only its teamspaces' "Member left the teamspace").
func recordWorkspaceMemberRemovalAudit(app core.App, organizationID, actorID, workspaceID, userID string) error {
	action := "workspace_member.remove"
	if actorID == userID {
		action = "workspace_member.leave"
	}
	return recordOrganizationAuditEvent(app, organizationAuditEvent{
		OrganizationID: organizationID, WorkspaceID: workspaceID, ActorID: actorID,
		Action: action, TargetType: "workspace_member", TargetID: userID,
	})
}

// workspaceMemberProvisionedBySCIM says whether the workspace's organization
// has its identity provider decide that this person belongs: someone it
// provisioned would only be put back by leaving, so they ask an administrator
// instead. People the provider does not manage, such as the owner who set the
// organization up, leave like anywhere else.
func workspaceMemberProvisionedBySCIM(app core.App, workspaceID, userID string) (bool, error) {
	var managed int
	err := app.DB().NewQuery(`SELECT COUNT(*) FROM {{leafen_scim_settings}} [[setting]]
		JOIN {{leafen_workspaces}} [[workspace]] ON [[workspace]].[[organization]] = [[setting]].[[organization_id]]
		JOIN {{leafen_organization_memberships}} [[membership]]
			ON [[membership]].[[organization]] = [[setting]].[[organization_id]]
		WHERE [[workspace]].[[id]] = {:workspaceId} AND [[setting]].[[enabled]] = 1
			AND [[membership]].[[user]] = {:userId} AND [[membership]].[[scim_managed]] = 1`).
		Bind(dbx.Params{"workspaceId": workspaceID, "userId": userID}).Row(&managed)
	return managed > 0, err
}
