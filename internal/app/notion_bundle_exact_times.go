package app

import (
	"database/sql"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// A bundle's pages and database pages come to the migration with the times
// their workspace keeps, to the millisecond. Leafen's Notion API writes them
// to the minute, as Notion's does (notion_timestamps.go), and the migration
// keeps what it reads: a Leafen file brought into a workspace that has pages,
// which goes through a bundle, kept its pages made and changed at their
// minute, where a new workspace takes the same file whole, to the millisecond
// (2026-12-02). A page's time is its exact one only where the API's minute is
// that time's minute; any other stays as the API wrote it.
//
// A database the API gives to the millisecond already, its record's times,
// which a Leafen file's restore keeps; the migration gives a full-page
// database's page, record and first data source those times, as Notion
// gives a full-page database, its block and its data source one time (seen
// 2026-12-02: a rename or a new row moved none of them). Its page's own last
// change here moves with its rows too, so it isn't the database's.

// exactTimes gives the pages and blocks in a bundle's answer, still named by
// their Leafen IDs, their exact made and last changed times.
func (ids notionBundleIDs) exactTimes(value any) error {
	objects, blocks := map[string][]map[string]any{}, map[string][]map[string]any{}
	notionBundleObjects(value, func(object map[string]any) {
		id, _ := object["id"].(string)
		switch {
		case id != "" && object["object"] == "page":
			objects[id] = append(objects[id], object)
		case id != "" && object["object"] == "block":
			blocks[id] = append(blocks[id], object)
		}
	})
	if err := ids.exactBlockTimes(blocks); err != nil {
		return err
	}
	for id, found := range objects {
		created, edited, err := notionBundlePageTimes(ids, id)
		if err != nil {
			return err
		}
		for _, object := range found {
			notionBundleExactTime(object, "created_time", created)
			notionBundleExactTime(object, "last_edited_time", edited)
		}
	}
	return nil
}

// notionBundleStrings gives each string in a JSON value to change.
func notionBundleStrings(value any, change func(string) string) any {
	switch typed := value.(type) {
	case string:
		return change(typed)
	case map[string]any:
		for key, child := range typed {
			typed[key] = notionBundleStrings(child, change)
		}
		return typed
	case []any:
		for index, child := range typed {
			typed[index] = notionBundleStrings(child, change)
		}
		return typed
	}
	return value
}

// notionBundlePageTimes reads when the page the API names by publicID was
// made and last changed: a database page's by its own, else its record's;
// none for one it doesn't find.
func notionBundlePageTimes(ids notionBundleIDs, publicID string) (time.Time, time.Time, error) {
	app := ids.app
	if identity, err := resolveNotionObjectIdentity(app, notionObjectIdentityRowPage, publicID); err == nil {
		var created, updated int64
		err := app.DB().NewQuery(`SELECT [[created]], [[updated]] FROM {{leafen_database_row_pages}} WHERE [[row_id]] = {:id}`).
			Bind(dbx.Params{"id": identity.InternalID}).Row(&created, &updated)
		if errors.Is(err, sql.ErrNoRows) {
			return time.Time{}, time.Time{}, nil
		}
		return time.UnixMilli(created), time.UnixMilli(updated), err
	}
	pageID, ok := normalizeNotionUUIDRequest(publicID)
	if !ok {
		return time.Time{}, time.Time{}, nil
	}
	return notionBundlePageRecordTimes(app, pageID)
}

// notionBundlePageRecordTimes reads when a page record was made and last
// changed; none for one it doesn't find.
func notionBundlePageRecordTimes(app core.App, pageID string) (time.Time, time.Time, error) {
	var created, updated string
	err := app.DB().NewQuery(`SELECT [[created]], [[updated]] FROM {{leafen_pages}} WHERE [[id]] = {:id}`).
		Bind(dbx.Params{"id": pageID}).Row(&created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	made, _ := types.ParseDateTime(created)
	changed, _ := types.ParseDateTime(updated)
	return made.Time(), changed.Time(), nil
}

// notionBundleExactTime writes at for the object's time where the API wrote
// at's minute.
func notionBundleExactTime(object map[string]any, key string, at time.Time) {
	written, _ := object[key].(string)
	if at.IsZero() || written == "" || written != notionMinuteTimestamp(at) {
		return
	}
	object[key] = at.UTC().Format("2006-01-02T15:04:05.000Z")
}
