package app

import (
	"maps"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A person's profile reads their pages and their events a window at a time,
// each window twice the one before (eachWindow), and leaves out what the
// reader may not open before it keeps any, until it holds what it shows or
// nothing is left: a page or an event the reader doesn't open takes no place
// of one they do. Whether the reader opens a page is asked once a profile.

// personPageReads says which pages the reader opens, asking of each once.
type personPageReads struct {
	app      core.App
	readerID string
	known    map[string]bool
}

func newPersonPageReads(app core.App, readerID string) *personPageReads {
	return &personPageReads{app: app, readerID: readerID, known: map[string]bool{}}
}

// of says, of the pages, which the reader opens (readablePageIDs).
func (reads *personPageReads) of(pageIDs []string) (map[string]bool, error) {
	asked, seen := []string{}, map[string]bool{}
	for _, id := range pageIDs {
		if _, known := reads.known[id]; !known && !seen[id] {
			asked, seen[id] = append(asked, id), true
		}
	}
	if len(asked) == 0 {
		return reads.known, nil
	}
	readable, err := readablePageIDs(reads.app, reads.readerID, asked)
	if err != nil {
		return nil, err
	}
	for _, id := range asked {
		reads.known[id] = readable[id]
	}
	return reads.known, nil
}

// readPersonPagesShown are the pages the person made that the reader opens,
// last edited first, the first personPageLimit of them.
func readPersonPagesShown(app core.App, params dbx.Params, reads *personPageReads) ([]personPage, error) {
	shown := []personPage{}
	err := eachWindow(personPageCandidateLimit, func(size int, last *personPage) ([]personPage, error) {
		window := dbx.Params{"limit": size, "afterUpdated": "", "afterId": ""}
		maps.Copy(window, params)
		if last != nil {
			window["afterUpdated"], window["afterId"] = last.EditedAt, last.PageID
		}
		pages := []personPage{}
		// The person's pages are read by their maker in the workspace, the
		// trash, import and row marks after the row (+): SQLite, which has no
		// statistics, took the (workspace, import) index and read the
		// workspace's every page.
		err := app.DB().NewQuery(`
			SELECT [[id]], [[updated]], [[title]], [[icon]], [[icon_type]], [[kind]] AS [[page_kind]], ` + viewBlockDatabasePageSQL + ` AS [[view_block]]
			FROM {{leafen_pages}} [[page]]
			WHERE [[workspace]] = {:workspaceId} AND [[created_by]] = {:personId} AND +[[in_trash]] = 0
				AND [[deletion_job_id]] = '' AND +[[notion_import_staging]] = 0 AND COALESCE([[archived_at]], '') = ''
				AND +[[data_source_id]] = '' AND [[database_template]] = 0
				AND ({:afterId} = '' OR [[updated]] < {:afterUpdated} OR ([[updated]] = {:afterUpdated} AND [[id]] > {:afterId}))
			ORDER BY [[updated]] DESC, [[id]]
			LIMIT {:limit}
		`).Bind(window).All(&pages)
		return pages, err
	}, func(pages []personPage) (bool, error) {
		ids := make([]string, 0, len(pages))
		for _, page := range pages {
			ids = append(ids, page.PageID)
		}
		readable, err := reads.of(ids)
		if err != nil {
			return false, err
		}
		for _, page := range pages {
			if readable[page.PageID] {
				if shown = append(shown, page); len(shown) == personPageLimit {
					return true, nil
				}
			}
		}
		return false, nil
	})
	return shown, err
}

// personEvent is a page the person made or edited, or commented on — a
// database page's comments are its row's — as the events' windows read it:
// with the place in its own list, the page interactions' or the comments',
// that the next window goes on from.
type personEvent struct {
	PageID        string `db:"page_id"`
	Kind          string `db:"kind"`
	At            int64  `db:"occurred_at"`
	Source        string `db:"source"`
	InteractionAt int64  `db:"interaction_at"`
	CommentAt     string `db:"comment_at"`
	Key           string `db:"event_key"`
}

// personEventsSQL reads the person's next events, newest first, from both
// lists past where each was read to: a window takes the newest of the two,
// so what it takes of each is that list's next ones, and each goes on past
// its last one taken.
const personEventsSQL = `
		SELECT [[page_id]], [[kind]], [[occurred_at]], [[source]], [[interaction_at]], [[comment_at]], [[event_key]] FROM (
			SELECT [[page_id]], CASE [[interaction_type]] WHEN 'page.created' THEN 'created' ELSE 'edited' END AS [[kind]],
				[[occurred_at]], 'i' AS [[source]], [[occurred_at]] AS [[interaction_at]], '' AS [[comment_at]], [[event_id]] AS [[event_key]]
			FROM {{leafen_page_interactions}}
			WHERE [[workspace_id]] = {:workspaceId} AND [[user_id]] = {:personId}
				AND [[interaction_type]] IN ('page.created', 'page.edited')
				AND ({:interactionKey} = '' OR [[occurred_at]] < {:interactionAt}
					OR ([[occurred_at]] = {:interactionAt} AND [[event_id]] < {:interactionKey}))
			ORDER BY [[occurred_at]] DESC, [[event_id]] DESC LIMIT {:limit})
		UNION ALL
		SELECT [[page_id]], [[kind]], [[occurred_at]], [[source]], [[interaction_at]], [[comment_at]], [[event_key]] FROM (
			SELECT CASE [[target_kind]] WHEN 'database_row' THEN [[target_id]] ELSE [[page_id]] END AS [[page_id]],
				'commented' AS [[kind]], CAST((julianday([[created_at]]) - 2440587.5) * 86400000 AS INTEGER) AS [[occurred_at]],
				'c' AS [[source]], 0 AS [[interaction_at]], [[created_at]] AS [[comment_at]], [[id]] AS [[event_key]]
			FROM {{leafen_comments}}
			WHERE [[workspace_id]] = {:workspaceId} AND [[author_id]] = {:personId} AND [[target_kind]] IN ('page', 'database_row')
				AND ({:commentKey} = '' OR [[created_at]] < {:commentAt}
					OR ([[created_at]] = {:commentAt} AND [[id]] < {:commentKey}))
			ORDER BY [[created_at]] DESC, [[id]] DESC LIMIT {:limit})
		ORDER BY [[occurred_at]] DESC, [[source]] DESC, [[comment_at]] DESC, [[event_key]] DESC
		LIMIT {:limit}`

// readPersonEventsShown reads the person's events newest first: those on
// pages the reader opens, the first personActivityLimit of them when the
// activity is shown, and the first personActivityPageLimit pages of them the
// person made or edited, whose collaborators count.
func readPersonEventsShown(app core.App, params dbx.Params, reads *personPageReads, withActivity bool) ([]personActivity, []string, error) {
	activity, worked, listed := []personActivity{}, []string{}, map[string]bool{}
	after := dbx.Params{"interactionAt": int64(0), "interactionKey": "", "commentAt": "", "commentKey": ""}
	err := eachWindow(personActivityEventWindow, func(size int, _ *personEvent) ([]personEvent, error) {
		window := dbx.Params{"limit": size}
		maps.Copy(window, params)
		maps.Copy(window, after)
		events := []personEvent{}
		err := app.DB().NewQuery(personEventsSQL).Bind(window).All(&events)
		return events, err
	}, func(events []personEvent) (bool, error) {
		ids := make([]string, 0, len(events))
		for _, event := range events {
			ids = append(ids, event.PageID)
		}
		readable, err := reads.of(ids)
		if err != nil {
			return false, err
		}
		for _, event := range events {
			if event.Source == "c" {
				after["commentAt"], after["commentKey"] = event.CommentAt, event.Key
			} else {
				after["interactionAt"], after["interactionKey"] = event.InteractionAt, event.Key
			}
			if !readable[event.PageID] {
				continue
			}
			// The people they work with most are those who edit the same pages.
			if event.Kind != "commented" && !listed[event.PageID] && len(worked) < personActivityPageLimit {
				worked, listed[event.PageID] = append(worked, event.PageID), true
			}
			if withActivity && len(activity) < personActivityLimit {
				activity = append(activity, personActivity{PageID: event.PageID, Kind: event.Kind, At: event.At})
			}
		}
		return (!withActivity || len(activity) == personActivityLimit) && len(worked) == personActivityPageLimit, nil
	})
	return activity, worked, err
}
