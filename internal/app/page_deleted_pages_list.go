package app

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The workspace owner's list of the pages in their 30 days after a permanent
// deletion (보안 › 데이터 보존) — pages, database items, templates and
// databases (page_deletion_hold_kinds.go) — and bringing one back or deleting
// it at once, name and reach only the pages the owner reads as a person
// (owner_listed_pages.go): a template or a database as they read the page
// holding its database.

// deletedPageLinesReadPerRequest is how many lines one request of the list
// reads at most, past those the reader does not read: a workspace whose held
// pages are mostly a private teamspace's its owner has not joined answers
// each request at once and goes on with the next, where reading on to a full
// window read every held line in one request.
const deletedPageLinesReadPerRequest = 5 * pageDeletionHoldListWindow

type storedDeletedPageLine struct {
	PageID    string `db:"page_id"`
	Title     string `db:"title"`
	Icon      string `db:"icon"`
	Row       bool   `db:"row"`
	Kind      string `db:"kind"`
	JudgedBy  string `db:"judged_by"`
	ActorName string `db:"actor_name"`
	RequestID string `db:"request_id"`
	HeldAt    int64  `db:"held_at"`
	PurgeAt   int64  `db:"purge_at"`
	LegalHold bool   `db:"legal_hold"`
}

// readDeletedPages gives the owner a window of the workspace's pages in their
// 30 days that they read, newest first; nextCursor goes on from the last, ""
// once all are read.
func readDeletedPages(event *core.RequestEvent) error {
	user, ok := authenticatedUser(event)
	if !ok {
		return apiError(event, http.StatusUnauthorized, errorCodeUnauthorized, "Login required.")
	}
	workspaceID := strings.TrimSpace(event.Request.PathValue("workspaceId"))
	if _, err := authorizeWorkspace(event.App, user.Id, workspaceID, permissionWorkspaceOwner); err != nil {
		return pagePermanentDeleteError(event, err, "deleted-pages-authorize")
	}
	after, err := decodeTimeIDCursor(event.Request.URL.Query().Get("cursor"))
	if err != nil {
		return apiError(event, http.StatusBadRequest, errorCodePagePermanentDeleteInvalid, "Give the nextCursor of the last list, or none to start.")
	}
	rows, next, err := readDeletedPageLines(event.App, user.Id, workspaceID, after)
	if err == nil {
		err = markDeletedPagesKeptBelow(event.App, workspaceID, rows)
	}
	if err != nil {
		return pagePermanentDeleteError(event, errors.Join(errPagePermanentDeleteUnavailable, err), "deleted-pages")
	}
	response := pageDeletedPagesResponse{Pages: make([]pageDeletedPageRecord, 0, len(rows)), NextCursor: next}
	for _, row := range rows {
		title := row.Title
		if row.Row {
			title = databaseRowTitleText(row.Title)
		}
		actorName := row.ActorName
		// The trash's own 30 days deleted it, not the person it ran as.
		if strings.HasPrefix(row.RequestID, pageTrashRetentionRequestPrefix) {
			actorName = ""
		}
		response.Pages = append(response.Pages, pageDeletedPageRecord{
			PageID: row.PageID, Title: title, Icon: row.Icon, Row: row.Row, Kind: row.Kind, DeletedByName: actorName,
			DeletedAt: row.HeldAt, PurgeAt: row.PurgeAt, LegalHold: row.LegalHold,
		})
	}
	// Each title as its reader reads it, and its spans while it holds a
	// mention, for a plain title to say each one (page_title_spans.go).
	titles := make(map[string]*string, len(response.Pages))
	for index := range response.Pages {
		if response.Pages[index].Kind == deletedPageKindPage {
			titles[response.Pages[index].PageID] = &response.Pages[index].Title
		}
	}
	pageTitlesAsRead(event.App, user.Id, titles, true)
	spans := pageTitlesSpansAsRead(event.App, user.Id, titles)
	for index := range response.Pages {
		response.Pages[index].TitleSpans = spans[response.Pages[index].PageID]
	}
	return event.JSON(http.StatusOK, response)
}

// readDeletedPageLines reads a window of the pages in their 30 days that the
// reader reads, from the cursor on, reading on past those they don't until
// the window is full, none are left or the request has read
// deletedPageLinesReadPerRequest lines; next goes on from the last line read,
// so a window may come short, or empty, with more to come. Each window's
// lines are judged together (owner_listed_pages.go).
func readDeletedPageLines(
	app core.App, readerID, workspaceID string, after timeIDCursor,
) ([]storedDeletedPageLine, string, error) {
	app = withAccessMemo(app)
	lines := []storedDeletedPageLine{}
	for read := 0; ; {
		rows := []storedDeletedPageLine{}
		if err := app.DB().NewQuery(`
			SELECT [[line]].[[page_id]], [[line]].[[icon]], [[line]].[[actor_name]], [[line]].[[kind]], [[line]].[[judged_by]],
				[[line]].[[request_id]], [[line]].[[held_at]], [[line]].[[purge_at]],
				[[line]].[[kind]] IN ('` + deletedPageKindRow + `', '` + deletedPageKindTemplate + `') AS [[row]],
				` + deletedPageLineTitleSQL("[[line]]") + ` AS [[title]],
				` + legalHoldRetainsPageSQL("[[line]].[[judged_by]]", "[[line]].[[workspace_id]]") + ` AS [[legal_hold]]
			FROM (SELECT [[kept]].[[page_id]], [[kept]].[[workspace_id]], COALESCE([[page]].[[icon]], '') AS [[icon]],
				COALESCE([[actor]].[[name]], '') AS [[actor_name]],
				` + deletionHoldKindSQL("[[kept]].[[page_id]]", "[[page]]") + ` AS [[kind]],
				` + deletionHoldJudgedPageSQL("[[kept]].[[page_id]]") + ` AS [[judged_by]],
				[[kept]].[[request_id]], [[kept]].[[held_at]], [[kept]].[[purge_at]], [[page]].[[title]] AS [[page_title]]
			FROM {{leafen_page_deletion_holds}} AS [[kept]]
			LEFT JOIN {{leafen_pages}} AS [[page]] ON [[page]].[[id]] = [[kept]].[[page_id]]
			LEFT JOIN {{users}} AS [[actor]] ON [[actor]].[[id]] = [[kept]].[[actor_id]]
			WHERE [[kept]].[[workspace_id]] = {:workspaceId}
				AND ({:afterId} = '' OR [[kept]].[[held_at]] < {:afterAt}
					OR ([[kept]].[[held_at]] = {:afterAt} AND [[kept]].[[page_id]] > {:afterId}))
			ORDER BY [[kept]].[[held_at]] DESC, [[kept]].[[page_id]] LIMIT {:limit}) AS [[line]]
			ORDER BY [[line]].[[held_at]] DESC, [[line]].[[page_id]]
		`).Bind(dbx.Params{
			"workspaceId": workspaceID, "afterAt": after.At, "afterId": after.ID, "limit": pageDeletionHoldListWindow,
		}).All(&rows); err != nil {
			return nil, "", err
		}
		pageIDs := make([]string, 0, len(rows))
		for _, row := range rows {
			pageIDs = append(pageIDs, row.JudgedBy)
		}
		reads, err := listedPagesPersonReads(app, readerID, pageIDs)
		if err != nil {
			return nil, "", err
		}
		for _, row := range rows {
			if reads[row.JudgedBy] && len(lines) == pageDeletionHoldListWindow {
				// A line past the full window: the next window starts at it.
				return lines, encodeTimeIDCursor(after.At, after.ID), nil
			}
			if reads[row.JudgedBy] {
				lines = append(lines, row)
			}
			after = timeIDCursor{At: row.HeldAt, ID: row.PageID}
		}
		if len(rows) < pageDeletionHoldListWindow {
			return lines, "", nil
		}
		if read += len(rows); read >= deletedPageLinesReadPerRequest {
			return lines, encodeTimeIDCursor(after.At, after.ID), nil
		}
	}
}

// deletedPageLineTitleSQL is the title of a line of the list aliased: a
// page's own, a row's title value, a template's name and a database's, a
// row's and a template's as a row's title value reads.
func deletedPageLineTitleSQL(line string) string {
	return `(CASE ` + line + `.[[kind]]
		WHEN '` + deletedPageKindRow + `' THEN COALESCE((
			SELECT [[value]].[[value]] FROM {{leafen_database_row_values}} AS [[value]]
			JOIN {{leafen_database_properties}} AS [[property]]
				ON [[property]].[[id]] = [[value]].[[property_id]] AND [[property]].[[type]] = 'title'
			WHERE [[value]].[[row_id]] = ` + line + `.[[page_id]] LIMIT 1), '')
		WHEN '` + deletedPageKindTemplate + `' THEN COALESCE((
			SELECT json_quote(` + databaseTemplateNameSQL("[[template]]") + `) FROM {{leafen_database_templates}} AS [[template]]
			WHERE [[template]].[[id]] = ` + line + `.[[page_id]]), '')
		WHEN '` + deletedPageKindDatabase + `' THEN ` + heldDatabaseTitleSQL(line+`.[[page_id]]`) + `
		ELSE COALESCE(` + line + `.[[page_title]], '') END)`
}

// deletedPageRequest authorizes the workspace's owner over one page in its 30
// days that they read and answers with the page.
func deletedPageRequest(txApp core.App, actorID, workspaceID, pageID string) (storedPageDeletionHold, error) {
	if _, err := authorizeWorkspace(txApp, actorID, workspaceID, permissionWorkspaceOwner); err != nil {
		return storedPageDeletionHold{}, err
	}
	hold, err := loadPageDeletionHold(txApp, pageID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && hold.WorkspaceID != workspaceID) {
		return storedPageDeletionHold{}, deletedPageNotHeld(txApp, workspaceID, pageID)
	}
	if err != nil {
		return storedPageDeletionHold{}, err
	}
	judgedBy, err := deletionHoldJudgedPage(txApp, pageID)
	if err != nil {
		return storedPageDeletionHold{}, err
	}
	if reads, err := personReadsListedPage(withAccessMemo(txApp), actorID, judgedBy); err != nil || !reads {
		return storedPageDeletionHold{}, deniedUnless(err)
	}
	return hold, nil
}
