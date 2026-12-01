package app

import (
	"context"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// storedTeamspaceRolePerson is a teamspace member with a role of their own on
// its pages (teamspace_member_page_roles.go), named as a share window names
// a share's person or group.
type storedTeamspaceRolePerson struct {
	PrincipalType  string `db:"principal_type"`
	PrincipalID    string `db:"principal_id"`
	PrincipalLabel string `db:"principal_label"`
	PrincipalEmail string `db:"principal_email"`
	PrincipalUser  string `db:"principal_user_id"`
	Guest          bool   `db:"principal_guest"`
	Restricted     bool   `db:"principal_restricted"`
	PageRole       string `db:"page_role"`
	Total          int    `db:"total"`
}

// loadTeamspaceRolePeople reads, in the order they were added, up to limit of
// a teamspace's members with a role of their own on its pages, each counting
// them all (Total).
func loadTeamspaceRolePeople(ctx context.Context, app core.App, workspaceID, teamspaceID string, limit int) ([]storedTeamspaceRolePerson, error) {
	people := []storedTeamspaceRolePerson{}
	err := app.DB().NewQuery(`
		SELECT [[permission]].[[principal_type]],[[permission]].[[principal_id]],` + publicMutationPrincipalColumnsSQL + `,
			[[permission]].[[page_role]], COUNT(*) OVER () AS [[total]]
		FROM {{leafen_teamspace_members}} [[permission]]
		` + publicMutationPrincipalJoinsSQL + `
		WHERE [[permission]].[[workspace_id]]={:workspaceId} AND [[permission]].[[teamspace_id]]={:teamspaceId}
			AND [[permission]].[[deleted_at]]=0 AND [[permission]].[[role]]='member' AND [[permission]].[[page_role]]!=''
		ORDER BY [[permission]].[[created_at]],[[permission]].[[id]]
		LIMIT {:limit}
	`).WithContext(ctx).Bind(dbx.Params{"workspaceId": workspaceID, "teamspaceId": teamspaceID, "limit": limit}).All(&people)
	return people, err
}
