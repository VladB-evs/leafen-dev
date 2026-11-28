package smoke

import (
	"net/http"
	"testing"
)

// A page's public web link is read with no account, only that page and only
// while the link is on; a person of the page's organization who opens it
// works in the page as the link's role says, and no one outside it does.
// Turned off, the same link reads nothing and gives no one the page.
func (r *realm) publicWebLinkUntilTurnedOff(t *testing.T) {
	s := r.site
	page := r.newPage(t, r.owner, "Published page", "")
	r.writeText(t, r.owner, page, "Read by anyone with the link.").want(t, "the owner writing", "", http.StatusCreated, http.StatusOK)
	snapshot := func(token, pageID string) accessAnswer {
		body := map[string]any{"action": "snapshot", "sourceKind": "share", "token": token}
		if pageID != "" {
			body["pageId"] = pageID
		}
		return s.call(t, "", http.MethodPost, "/public-content", body)
	}
	if state := r.shareState(t, r.owner, page); state.WebSharingEnabled {
		t.Fatal("a new page's public web link is on before anyone turned it on")
	}
	state := r.share(t, r.owner, page, map[string]any{"action": "set_web_sharing", "enabled": true})
	if !state.WebSharingEnabled || state.ShareLink == nil || state.ShareLink.Token == "" {
		t.Fatalf("turning the web link on answered %+v", state)
	}
	token := state.ShareLink.Token
	var read struct {
		RootPageID string `json:"rootPageId"`
		Page       struct {
			Title string `json:"title"`
		} `json:"page"`
	}
	snapshot(token, "").want(t, "reading by the link signed out", "", http.StatusOK).into(t, &read)
	if read.RootPageID != page || read.Page.Title != "Published page" {
		t.Fatalf("the link read the page %s %q", read.RootPageID, read.Page.Title)
	}
	for _, other := range []string{r.privatePage, r.sharedPage} {
		snapshot(token, other).want(t, "reading another page by the link", "LEAFEN_PUBLIC_CONTENT_NOT_FOUND", http.StatusNotFound)
	}
	snapshot("made-up-link", "").want(t, "reading by a made-up link", "LEAFEN_PUBLIC_CONTENT_NOT_FOUND", http.StatusNotFound)
	s.call(t, "", http.MethodGet, "/pages/"+page, nil).want(t, "the API signed out", "LEAFEN_UNAUTHORIZED", http.StatusUnauthorized)
	var joined struct {
		PageID string `json:"pageId"`
		Role   string `json:"role"`
	}
	join := func(person accessPerson, token string) accessAnswer {
		return s.call(t, person.token, http.MethodPost, "/share-links/join", map[string]any{"token": token})
	}
	join(r.colleague, token).want(t, "a member of the organization opening the link", "", http.StatusOK).into(t, &joined)
	if joined.PageID != page || joined.Role != "view" {
		t.Fatalf("opening the link joined the page %s as %q", joined.PageID, joined.Role)
	}
	s.call(t, r.colleague.token, http.MethodGet, "/pages/"+page, nil).want(t, "reading the page joined by its link", "", http.StatusOK)
	r.writeText(t, r.colleague, page, "Past the link's role.").
		want(t, "writing in a page joined by a link to view", "LEAFEN_PERMISSION_DENIED", http.StatusForbidden)
	join(r.away, token).want(t, "someone outside the organization opening the link", "LEAFEN_PUBLIC_MUTATION_DENIED", http.StatusForbidden)
	s.call(t, r.away.token, http.MethodGet, "/pages/"+page, nil).
		want(t, "someone outside the organization reading after", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)
	join(r.member, "made-up-link").want(t, "opening a made-up link", "LEAFEN_PUBLIC_MUTATION_NOT_FOUND", http.StatusNotFound)

	if answer := r.shareAnswer(t, r.member, page, map[string]any{"action": "set_web_sharing", "enabled": false}); answer.ok() {
		t.Fatalf("a member the page isn't shared with turned its link off: %s", answer)
	}
	state = r.share(t, r.owner, page, map[string]any{"action": "set_web_sharing", "enabled": false})
	if state.WebSharingEnabled {
		t.Fatal("the web link is still on after it was turned off")
	}
	snapshot(token, "").want(t, "reading by the link after it was turned off", "LEAFEN_PUBLIC_CONTENT_NOT_FOUND", http.StatusNotFound)
	join(r.member, token).want(t, "opening the link after it was turned off", "LEAFEN_PUBLIC_MUTATION_NOT_FOUND", http.StatusNotFound)
	s.call(t, r.colleague.token, http.MethodGet, "/pages/"+page, nil).
		want(t, "reading by the link's role after it was turned off", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)
}

// teamspaceChange sends one change to the workspace's teamspaces as the person.
func (r *realm) teamspaceChange(t *testing.T, person accessPerson, change map[string]any) accessAnswer {
	t.Helper()
	body := map[string]any{"requestId": accessRequestID("teamspace")}
	for name, value := range change {
		body[name] = value
	}
	return r.site.call(t, person.token, http.MethodPost, "/workspaces/"+r.workspaceID+"/teamspace-mutations", body)
}

// newTeamspace makes a teamspace with the access and the roles given, and
// answers its id and revision.
func (r *realm) newTeamspace(t *testing.T, name, access, memberRole, openRole string) (string, int) {
	t.Helper()
	var made struct {
		TeamspaceID string `json:"teamspaceId"`
		Revision    int    `json:"revision"`
	}
	r.teamspaceChange(t, r.owner, map[string]any{
		"action": "create", "expectedRevision": 0, "name": name, "icon": "", "description": "", "access": access,
		"memberPageRole": memberRole, "openPageRole": openRole, "membersCanInvite": false, "membersCanEditSidebar": true,
		"disablePublishing": false, "disableGuests": false, "disableExport": false,
	}).want(t, "making the teamspace "+name, "", http.StatusOK, http.StatusCreated).into(t, &made)
	return made.TeamspaceID, made.Revision
}

// teamspaceNames are the teamspaces the person's list of them names.
func (r *realm) teamspaceNames(t *testing.T, person accessPerson) []string {
	t.Helper()
	var list struct {
		Teamspaces []struct {
			Name string `json:"name"`
		} `json:"teamspaces"`
	}
	r.site.call(t, person.token, http.MethodGet, "/workspaces/"+r.workspaceID+"/teamspaces", nil).
		want(t, person.name+" listing the teamspaces", "", http.StatusOK).into(t, &list)
	names := []string{}
	for _, teamspace := range list.Teamspaces {
		names = append(names, teamspace.Name)
	}
	return names
}

// A private teamspace's pages are its members': a workspace member outside
// it neither reads them nor sees it listed, and one taken out of it loses
// them. An open teamspace's pages are read by the whole workspace as its
// open role says, and changed only by its members.
func (r *realm) teamspacePagesAreItsMembers(t *testing.T) {
	s := r.site
	var revision int
	r.teamID, revision = r.newTeamspace(t, "Private team", "private", "edit", "none")
	r.teamPage = r.newPage(t, r.owner, "Team page", r.teamID)
	for _, person := range []accessPerson{r.member, r.colleague} {
		s.call(t, person.token, http.MethodGet, "/pages/"+r.teamPage, nil).
			want(t, person.name+" reading before joining", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)
	}
	var added struct {
		Revision int `json:"revision"`
	}
	r.teamspaceChange(t, r.owner, map[string]any{
		"action": "add_member", "teamspaceId": r.teamID, "expectedRevision": revision,
		"principalType": "user", "principalId": r.member.id, "memberRole": "member",
	}).want(t, "adding the member to the teamspace", "", http.StatusOK, http.StatusCreated).into(t, &added)
	s.call(t, r.member.token, http.MethodGet, "/pages/"+r.teamPage, nil).want(t, "the teamspace's member reading", "", http.StatusOK)
	r.writeText(t, r.member, r.teamPage, "A teamspace member's text.").want(t, "the teamspace's member writing", "", http.StatusCreated, http.StatusOK)
	s.call(t, r.colleague.token, http.MethodGet, "/pages/"+r.teamPage, nil).
		want(t, "a workspace member outside the teamspace reading", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)
	for _, name := range r.teamspaceNames(t, r.colleague) {
		if name == "Private team" {
			t.Fatal("a workspace member outside the private teamspace sees it listed")
		}
	}
	if answer := r.teamspaceChange(t, r.colleague, map[string]any{"action": "join", "teamspaceId": r.teamID, "expectedRevision": added.Revision}); answer.ok() {
		t.Fatalf("a workspace member joined the private teamspace by themself: %s", answer)
	}
	r.teamspaceChange(t, r.owner, map[string]any{
		"action": "remove_member", "teamspaceId": r.teamID, "expectedRevision": added.Revision,
		"principalType": "user", "principalId": r.member.id,
	}).want(t, "taking the member out of the teamspace", "", http.StatusOK)
	s.call(t, r.member.token, http.MethodGet, "/pages/"+r.teamPage, nil).
		want(t, "the member reading after being taken out", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)

	open, _ := r.newTeamspace(t, "Open team", "open", "edit", "view")
	openPage := r.newPage(t, r.owner, "Open team page", open)
	s.call(t, r.colleague.token, http.MethodGet, "/pages/"+openPage, nil).want(t, "the workspace reading the open teamspace's page", "", http.StatusOK)
	r.writeText(t, r.colleague, openPage, "Not a member's text.").
		want(t, "a non-member writing in the open teamspace", "LEAFEN_PERMISSION_DENIED", http.StatusForbidden)
	s.call(t, r.away.token, http.MethodGet, "/pages/"+openPage, nil).
		want(t, "the outsider reading the open teamspace's page", "LEAFEN_PAGE_NOT_FOUND", http.StatusNotFound)
}
