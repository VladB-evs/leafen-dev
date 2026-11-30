package app

import (
	"database/sql"
	"errors"
	"regexp"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/google/uuid"
)

// A data source query's next_cursor is "s:<snapshot>:<row>", as Notion's
// (seen 2026-11-29 on Notion, synthetic databases, at 2022-06-28's database
// query, 2025-09-03 and 2026-03-11): the row the next page starts at, after
// the name of the answer it goes on from — a new name for a query asked
// without a cursor, else the name its start_cursor carried (any text there
// goes on as well). Notion reads a start_cursor so, and so does this server:
//
//   - "" starts at the first row;
//   - "s:<snapshot>:<row>" asked by the query its name kept rows for goes on
//     through those rows from that row, and is refused when they don't hold
//     it (notion_data_source_query_snapshot.go);
//   - asked by any other query, it starts at that row when the query holds
//     it, and at the first row when the row is anything else the connection
//     reaches — another data source's row (a cursor of another query:
//     Notion starts that query over, so a program that carries one
//     database's cursor to the next reads all of it), a row its filter
//     leaves out or one in the trash, a page, a block, a database or a data
//     source;
//   - a bare row ID, as this server gave its cursors before, starts at that
//     row when the query holds it;
//   - anything else is refused: an s-cursor naming its row part (a row
//     written in capitals or without dashes, or naming nothing), any other
//     its whole text.

// newNotionQuerySnapshotName is the name a query's answer is kept under
// when its request carried none.
func newNotionQuerySnapshotName() string {
	return uuid.NewString()
}

// notionDataSourceQueryCursor is the next_cursor that starts at a row, after
// the answer's name.
func notionDataSourceQueryCursor(name, rowPublicID string) string {
	return "s:" + name + ":" + rowPublicID
}

// notionQueryCursorRow is a UUID as a cursor's row takes one: with its
// dashes, in small letters (Leafen's own IDs go too, leafenOwnObjectID).
var notionQueryCursorRow = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// readNotionQueryCursor is a start_cursor's name ("" for a bare row) and row,
// or false and the text its refusal names.
func readNotionQueryCursor(cursor string) (string, string, string, bool) {
	row, name := cursor, ""
	if rest, cut := strings.CutPrefix(cursor, "s:"); cut {
		named, after, found := strings.Cut(rest, ":")
		if !found || named == "" {
			return "", "", cursor, false
		}
		row, name = after, named
	}
	if !notionQueryCursorRow.MatchString(row) && !leafenOwnObjectID(row) {
		return "", "", row, false
	}
	return name, row, "", true
}

// notionQueryCursorRowID is the row a cursor's row names in the
// connection's workspace, or "".
func notionQueryCursorRowID(app core.App, identity notionOAuthBearerIdentity, row string) (string, error) {
	held, err := resolveNotionObjectIdentity(app, notionObjectIdentityRowPage, row)
	if err != nil && !errors.Is(err, errInvalidNotionObjectIdentity) {
		return "", err
	}
	if err != nil || held.Workspace != identity.WorkspaceID {
		return "", nil
	}
	return held.InternalID, nil
}

// notionDataSourceQueryOffset is the place in rows, found afresh, a query's
// start_cursor starts at, or false and the text its refusal names.
func notionDataSourceQueryOffset(
	app core.App, identity notionOAuthBearerIdentity, rows []string, name, row string,
) (int, bool, string, error) {
	held, err := notionQueryCursorRowID(app, identity, row)
	if err != nil {
		return 0, false, "", err
	}
	if offset := slices.Index(rows, held); held != "" && offset >= 0 {
		return offset, true, "", nil
	}
	if name == "" {
		return 0, false, row, nil
	}
	reached, err := notionCursorNamesReached(app, identity, row)
	return 0, reached, row, err
}

// notionCursorNamesReached reports whether an ID names a page (a database's
// row too), a block, a database or a data source the connection reaches.
func notionCursorNamesReached(app core.App, identity notionOAuthBearerIdentity, id string) (bool, error) {
	if database, err := resolveNotionObjectIdentity(app, notionObjectIdentityDatabase, id); err == nil {
		if database.Workspace != identity.WorkspaceID {
			return false, nil
		}
		_, _, err := loadNotionDatabaseContainer(app, identity, database.InternalID, permissionWorkspaceRead)
		if errors.Is(err, errDatabaseRowPageNotFound) {
			return false, nil
		}
		return err == nil, err
	}
	if source, err := resolveNotionObjectIdentity(app, notionObjectIdentityDataSource, id); err == nil {
		if source.Workspace != identity.WorkspaceID {
			return false, nil
		}
		_, err := authorizeNotionDataSourceParentCurrent(app, identity, source.InternalID, permissionWorkspaceRead)
		if errors.Is(err, errDatabaseRowPageNotFound) || errors.Is(err, sql.ErrNoRows) || isPermissionDenied(err) {
			return false, nil
		}
		return err == nil, err
	}
	_, found, err := notionNamedInsteadOf(app, identity, id, true)
	return found, err
}
