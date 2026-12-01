package app

import (
	"context"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A page that follows its teamspace's sharing lists in its share window the
// members who have a role of their own on the teamspace's pages
// (teamspace_member_page_roles.go) as Notion's does (seen 2026-12-01 in its
// Business trial, two tabs at different times): over the teamspace's row,
// "〈팀스페이스〉에 초대된 사용자 · 사용자 N명 · 〈role〉", which opens to each
// of them with their role, whose menu heads with "〈팀스페이스〉 사용자 사용
// 권한 권한에 따라". It is a group of the people the page inherits
// (populatePublicMutationInheritedAccess), marked as the teamspace's.
// Lowering or taking away one of them there unlinks the page from the
// teamspace's sharing first, as Notion's asks to (setPageTeamspacePersonRole).

const pageShareInheritanceTeamspacePerson = "teamspace_person"

// populatePublicMutationTeamspaceInvited adds the teamspace's group of
// members with roles of their own, where the page follows its teamspace.
func populatePublicMutationTeamspaceInvited(
	ctx context.Context, app core.App, authorization pageAuthorization, state *publicMutationState,
) error {
	teamspace := state.Teamspace
	if teamspace == nil || isDatabaseRowPageRecord(authorization.Page) {
		return nil
	}
	if _, held, err := pageTeamspaceRoles(app, state.WorkspaceID, teamspace.ID, state.PageID); err != nil || held {
		return err
	}
	people, err := loadTeamspaceRolePeople(ctx, app, state.WorkspaceID, teamspace.ID, publicMutationInheritedPeopleWindow)
	if err != nil || len(people) == 0 {
		return err
	}
	group := publicMutationInheritedGroup{
		PageID: teamspace.ID, PageTitle: teamspace.Name, Count: people[0].Total, Teamspace: true,
		People: []publicMutationInheritedPerson{},
	}
	top := 0
	for _, person := range people {
		top = max(top, pageShareRoleRank(person.PageRole))
		group.People = append(group.People, publicMutationInheritedPerson{
			PrincipalType: person.PrincipalType, PrincipalID: person.PrincipalID, Label: person.PrincipalLabel,
			Email: person.PrincipalEmail, UserID: person.PrincipalUser, Role: person.PageRole, Guest: person.Guest, Restricted: person.Restricted,
		})
	}
	group.Role = publicMutationRoleFor(pageAccessRole(top))
	state.InheritedGroups = append(state.InheritedGroups, group)
	return nil
}

// setPageTeamspacePersonRole gives a member with a role of their own on the
// teamspace's pages another one on this page: the page leaves the
// teamspace's sharing — cut from the page above where it follows one, and
// holding the teamspace's roles and its members' own ones as shares — then
// the member's share there takes the role, or goes.
func setPageTeamspacePersonRole(app core.App, authorization pageAuthorization, input publicMutationShareInheritanceInput, now time.Time) error {
	workspaceID, pageID := authorization.Workspace.WorkspaceID, authorization.Page.Id
	teamspaceID := authorization.Page.GetString("teamspace_id")
	if teamspaceID == "" || isDatabaseRowPageRecord(authorization.Page) {
		return publicMutationRefused("the page isn't a teamspace's page that follows its sharing")
	}
	_, teamspace, _, err := authorizeTeamspace(app, authorization.Workspace.PrincipalID, workspaceID, teamspaceID, false)
	if errors.Is(err, errTeamspaceNotFound) || err == nil && teamspace.ArchivedAt != 0 {
		return publicMutationRefused("the page's teamspace is archived or gone")
	}
	if err != nil {
		return err
	}
	if _, held, err := pageTeamspaceRoles(app, workspaceID, teamspaceID, pageID); err != nil {
		return err
	} else if held {
		return publicMutationRefused("the page holds its own sharing already: change the person's share on it")
	}
	member, err := loadActiveTeamspaceMember(app, teamspaceID, input.PrincipalType, input.PrincipalID)
	if err != nil || member.Role != teamspaceMemberRoleMember || member.PageRole == "" {
		return errors.Join(err, publicMutationRefused("principalId names no member with a role of their own on the teamspace's pages"))
	}
	ownerRole, memberRole, err := pageTeamspaceGroupRoles(app, workspaceID, teamspace, pageID)
	if err != nil {
		return err
	}
	if ids, err := loadPageAccessAncestorIDs(app, workspaceID, pageID); err != nil {
		return err
	} else if unlinked, err := pageShareUnlinked(app, pageID); err != nil {
		return err
	} else if len(ids) > 1 && !unlinked {
		if err := cutPageShareInheritance(app, authorization, now); err != nil {
			return err
		}
	}
	if _, err := app.DB().NewQuery(`
		INSERT INTO {{leafen_page_teamspace_roles}}
			([[page_id]],[[workspace_id]],[[teamspace_id]],[[owner_role]],[[member_role]],[[updated_by]],[[updated_at]])
		VALUES ({:pageId},{:workspaceId},{:teamspaceId},{:ownerRole},{:memberRole},{:actorId},{:now})
		ON CONFLICT ([[page_id]]) DO NOTHING
	`).Bind(dbx.Params{
		"pageId": pageID, "workspaceId": workspaceID, "teamspaceId": teamspaceID, "ownerRole": ownerRole, "memberRole": memberRole,
		"actorId": authorization.Workspace.PrincipalID, "now": now.UnixMilli(),
	}).Execute(); err != nil {
		return err
	}
	if err := copyTeamspaceMemberPageRolesOnto(app, authorization, teamspaceID, now); err != nil {
		return err
	}
	change := `UPDATE {{leafen_page_permissions}} SET [[role]]={:role},[[updated_at]]={:now}`
	if input.Role == "" {
		change = `DELETE FROM {{leafen_page_permissions}}`
	}
	_, err = app.DB().NewQuery(change + `
		WHERE [[workspace_id]]={:workspaceId} AND [[page_id]]={:pageId} AND [[principal_type]]={:type} AND [[principal_id]]={:id}
	`).Bind(dbx.Params{
		"workspaceId": workspaceID, "pageId": pageID, "type": input.PrincipalType, "id": input.PrincipalID, "role": input.Role, "now": now.UnixMilli(),
	}).Execute()
	return err
}
