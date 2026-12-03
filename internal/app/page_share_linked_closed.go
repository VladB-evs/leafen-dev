package app

import (
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The share window, once it has shared a page with people, asks which of the
// pages the page links to — a mention in its body, title or cells, a link
// to a page — those people still can't open, as Notion's window then says
// "일부 링크된 콘텐츠가 표시되지 않습니다" over the list and offers to let
// them read each (seen 2026-12-03 in Chrome at 1440, two tabs at two times:
// a page mentioning the sharer's private page shared with a member who
// couldn't open it; "사용 권한 허용" gave the member "읽기 허용" on it,
// "확인" changed nothing). Only pages the asker may share — their full
// access — are listed, since only those can be opened to them from here;
// the page itself and the pages under it, which its share reaches, are not.

const (
	maxShareLinkedClosedPrincipals = 20
	maxShareLinkedClosedPages      = 50
)

// shareLinkedClosedPage is a linked page as the window lists it.
type shareLinkedClosedPage struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Icon     string `json:"icon"`
	IconType string `json:"iconType"`
	Kind     string `json:"kind"`
}

func registerPageShareLinkedClosedRoutes(event *core.ServeEvent) {
	event.Router.GET(apiRoot+"/pages/{id}/share-linked-closed", readPageShareLinkedClosed)
}

func readPageShareLinkedClosed(event *core.RequestEvent) error {
	user, ok := authenticatedUser(event)
	if !ok {
		return apiError(event, http.StatusUnauthorized, errorCodeUnauthorized, "Login required.")
	}
	pageID := strings.TrimSpace(event.Request.PathValue("id"))
	principals := event.Request.URL.Query()["principal"]
	if pageID == "" || len(principals) == 0 || len(principals) > maxShareLinkedClosedPrincipals {
		return apiError(event, http.StatusBadRequest, errorCodeInvalidInput, "Name the people the page was shared with, as principal=user:<id> or principal=email:<address>.")
	}
	authorization, err := authorizePage(event.App, user.Id, pageID, permissionWorkspaceRead)
	if isPermissionDenied(err) {
		return apiError(event, http.StatusNotFound, errorCodePageNotFound, "Page not found.")
	} else if err != nil {
		return apiErrorWithCause(event, http.StatusInternalServerError, errorCodeGraphReadFailed,
			"Couldn't read the page's links.", "page_share_linked_closed", "authorize", errorCodeGraphReadFailed, err)
	}
	people := make([]string, 0, len(principals))
	for _, principal := range principals {
		kind, id, found := strings.Cut(strings.TrimSpace(principal), ":")
		switch {
		case !found || id == "" || len(id) > maxWorkspacePermissionIdentifierLength:
			return apiError(event, http.StatusBadRequest, errorCodeInvalidInput, "Check the principals: user:<id> or email:<address>.")
		case kind == "user":
			people = append(people, id)
		case kind == "email":
			// An address no account has proven opens nothing beyond the page's own share yet.
			account, err := pageShareEmailAccount(event.App, id)
			if err != nil {
				return apiErrorWithCause(event, http.StatusInternalServerError, errorCodeGraphReadFailed,
					"Couldn't read the page's links.", "page_share_linked_closed", "email", errorCodeGraphReadFailed, err)
			}
			people = append(people, account)
		default:
			return apiError(event, http.StatusBadRequest, errorCodeInvalidInput, "Check the principals: user:<id> or email:<address>.")
		}
	}
	pages, err := shareLinkedClosedPages(event.App, user.Id, authorization.Workspace.WorkspaceID, pageID, people)
	if err != nil {
		return apiErrorWithCause(event, http.StatusInternalServerError, errorCodeGraphReadFailed,
			"Couldn't read the page's links.", "page_share_linked_closed", "read", errorCodeGraphReadFailed, err)
	}
	return event.JSON(http.StatusOK, map[string]any{"pages": pages})
}

// shareLinkedClosedPages lists the pages page `pageID` links to that one of
// `people` can't read ("" for an address no account has proven) and the
// asker may share, in the order the page links them.
func shareLinkedClosedPages(app core.App, askerID, workspaceID, pageID string, people []string) ([]shareLinkedClosedPage, error) {
	linked := []shareLinkedClosedPage{}
	err := app.DB().NewQuery(`
		SELECT [[page]].[[id]], [[page]].[[title]], [[page]].[[icon]], [[page]].[[icon_type]], [[page]].[[kind]]
		FROM (
			SELECT [[target_page_id]], MIN([[source_position]]) AS [[at]] FROM {{leafen_block_page_references}}
			WHERE [[source_page_id]]={:page} AND [[workspace_id]]={:workspace} AND [[target_page_id]]!={:page}
			GROUP BY [[target_page_id]]
		) [[link]]
		JOIN {{leafen_pages}} [[page]] ON [[page]].[[id]]=[[link]].[[target_page_id]]
		WHERE [[page]].[[workspace]]={:workspace} AND [[page]].[[in_trash]]=0
		ORDER BY [[link]].[[at]], [[page]].[[id]]
		LIMIT {:limit}
	`).Bind(dbx.Params{"page": pageID, "workspace": workspaceID, "limit": maxShareLinkedClosedPages}).All(&linked)
	if err != nil {
		return nil, err
	}
	closed := []shareLinkedClosedPage{}
	for _, target := range linked {
		under, err := pageAncestryIncludes(app, target.ID, pageID)
		if err != nil {
			return nil, err
		}
		if under {
			continue
		}
		shut, err := linkedPageShutToSomeone(app, target.ID, people)
		if err != nil {
			return nil, err
		}
		if !shut {
			continue
		}
		if _, err := authorizePageBody(app, askerID, target.ID, permissionWorkspaceOwner); isPermissionDenied(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		closed = append(closed, target)
	}
	return closed, nil
}

// linkedPageShutToSomeone reports whether one of the people can't read the
// page; "" stands for an address no account has proven.
func linkedPageShutToSomeone(app core.App, pageID string, people []string) (bool, error) {
	for _, person := range people {
		if person == "" {
			return true, nil
		}
		if _, err := authorizePage(app, person, pageID, permissionWorkspaceRead); isPermissionDenied(err) {
			return true, nil
		} else if err != nil {
			return false, err
		}
	}
	return false, nil
}
