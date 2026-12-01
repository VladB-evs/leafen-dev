package app

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A page a Notion move brought keeps its making and its edits up to its
// Notion last edit as versions dated at Notion's times, by the account of
// the person who ran the move when the Notion person or integration who
// made or last changed it is one the move kept by name, matched to no member
// (notion_imported_authors.go). Its history names them as its record does:
// the first version by the kept maker, the others up to that last edit by
// the kept last editor, each by their imported record's ID and the name
// Notion gave them — in the page's updates, its version history and the
// agent's get-version-changes alike, which read the same list (2026-12-01: a
// row's 6 November edits in Notion read "You edited", by the person who
// moved it on 1 December). What anyone changes after is theirs.

// notionKeptVersionMinute is how far past the Notion last edit, which Notion
// gives to the minute, a version the move dated stands: rows Notion made in
// one minute are spread over it.
const notionKeptVersionMinute = int64(time.Minute / time.Millisecond)

// notionKeptVersionActors is a moved page's kept maker and last editor, its
// Notion last edit and the account its versions name instead.
type notionKeptVersionActors struct {
	Created  string `db:"created_source"`
	Edited   string `db:"edited_source"`
	EditedAt int64  `db:"edited_at"`
	Account  string `db:"account"`
}

// loadNotionKeptVersionActors reads them for a page; none for a page no move
// kept anyone for.
func loadNotionKeptVersionActors(app core.App, pageID string) (notionKeptVersionActors, error) {
	kept := notionKeptVersionActors{}
	err := app.DB().NewQuery(`
		SELECT [[authors]].[[created_source]], [[authors]].[[edited_source]], [[authors]].[[edited_at]],
			COALESCE([[page]].[[created_by]], '') AS [[account]]
		FROM {{leafen_notion_imported_authors}} AS [[authors]]
		JOIN {{` + pagesCollection + `}} AS [[page]] ON [[page]].[[id]] = [[authors]].[[page_id]]
		WHERE [[authors]].[[page_id]] = {:pageId}
	`).Bind(dbx.Params{"pageId": pageID}).One(&kept)
	if errors.Is(err, sql.ErrNoRows) {
		return notionKeptVersionActors{}, nil
	}
	return kept, err
}

// actor is who made a version of the page as its history names them.
func (kept notionKeptVersionActors) actor(cursor int, createdAt int64, actorID string) string {
	if actorID == "" || actorID != kept.Account || createdAt > kept.EditedAt+notionKeptVersionMinute {
		return actorID
	}
	named := kept.Edited
	if cursor == 0 {
		named = kept.Created
	}
	return cmpOr(strings.TrimSpace(named), actorID)
}

// namePageHistoryKeptActors names a page's versions' makers as its history
// does: a kept Notion person where the move dated a version for them.
func namePageHistoryKeptActors(app core.App, pageID string, versions []storedPageHistoryVersion) error {
	if len(versions) == 0 {
		return nil
	}
	kept, err := loadNotionKeptVersionActors(app, pageID)
	if err != nil {
		return err
	}
	for index, version := range versions {
		versions[index].ActorID = kept.actor(version.VersionCursor, version.CreatedAt, version.ActorID)
	}
	return nil
}

// pageHistoryVersionsBetween is a page's versions from low through through,
// oldest first, each by its maker as its history names them.
func pageHistoryVersionsBetween(app core.App, pageID string, low, through int) ([]storedPageHistoryVersion, error) {
	versions := []storedPageHistoryVersion{}
	if err := app.DB().NewQuery(`
		SELECT [[id]],[[page_id]],[[version_cursor]],[[actor_id]],[[source]],[[created_at]],[[connection_name]],[[connection_id]]
		FROM {{leafen_page_history_versions}}
		WHERE [[page_id]]={:pageId} AND [[version_cursor]]>={:low} AND [[version_cursor]]<={:through}
		ORDER BY [[version_cursor]]
	`).Bind(dbx.Params{"pageId": pageID, "low": low, "through": through}).All(&versions); err != nil {
		return nil, err
	}
	return versions, namePageHistoryKeptActors(app, pageID, versions)
}

// notionKeptActorProfiles names the kept Notion people and integrations
// among a history's makers, an integration as an app is named.
func notionKeptActorProfiles(app core.App, actorIDs []string, known map[string]bool) ([]pageHistoryActorProfile, error) {
	profiles := []pageHistoryActorProfile{}
	for _, actorID := range actorIDs {
		if known[actorID] || !strings.HasPrefix(actorID, importedPeopleSourcePrefix) {
			continue
		}
		row := struct {
			Name string `db:"display_name"`
			Kind string `db:"kind"`
		}{}
		err := app.DB().NewQuery(`SELECT [[display_name]], [[kind]] FROM {{leafen_notion_imported_people}}
			WHERE [[source_id]] = {:source} ORDER BY [[workspace_id]] LIMIT 1`).Bind(dbx.Params{"source": actorID}).One(&row)
		if errors.Is(err, sql.ErrNoRows) || err == nil && row.Name == "" {
			continue
		}
		if err != nil {
			return nil, err
		}
		known[actorID] = true
		profiles = append(profiles, pageHistoryActorProfile{UserID: actorID, DisplayName: row.Name, App: row.Kind == notionMigrationPersonIntegration})
	}
	return profiles, nil
}
