package app

import (
	"encoding/json"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Matching an imported person to a member later is matching them before the
// move: what a move or a Notion migration kept by the person's stand-in
// becomes the member's, as it would have been had they been paired then. Not
// only the mentions and person values the mapping rewrites page by page
// (imported_people_mapping_apply.go), but the records that name who did
// something: their reactions, the pages, database pages and blocks they made,
// those they last changed while that edit stands (the stand-in editor's rule,
// notionImportedAuthorsOf, importedBlockAuthorsOf), the moved comments they
// wrote, which keep their words and time — the line naming them included —
// and the versions of a moved page's history they made. None of it is an
// edit: no page reads as changed by the mapping (2026-12-02: a person matched
// later still read as their stand-in on their reactions and on the pages they
// made).

// mapImportedPeopleRecords makes the records the mapped people's stand-ins
// hold the members' they were mapped to, in the workspace. An invitee or a
// person left out holds no record: they stay as they were.
func mapImportedPeopleRecords(app core.App, workspaceID string, mappings map[string]string) error {
	targets := make([]string, 0, len(mappings))
	for _, target := range mappings {
		targets = append(targets, target)
	}
	members, err := eligibleImportedPeopleTargets(app, workspaceID, targets)
	if err != nil {
		return err
	}
	pairs := map[string]string{}
	for source, target := range mappings {
		if members[target] && validImportedPeopleSourceID(source) {
			pairs[source] = target
		}
	}
	return mapImportedPeoplePairs(app, workspaceID, pairs)
}

// importedPersonEditStandsSQL reports whether the page aliased still reads
// as last changed by the kept editor of the authors row aliased: it hasn't
// been changed since, by its record's time or, for a database page, its own.
const importedPersonEditStandsSQL = `([[authors]].[[edited_at]] = CAST(ROUND((julianday([[page]].[[updated]]) - 2440587.5) * 86400000) AS INTEGER)
	OR [[authors]].[[edited_at]] = (SELECT [[body]].[[updated]] FROM {{leafen_database_row_pages}} AS [[body]] WHERE [[body]].[[row_id]] = [[page]].[[id]])
	OR [[authors]].[[edited_at]] = (SELECT [[row]].[[updated]] FROM {{leafen_database_rows}} AS [[row]] WHERE [[row]].[[id]] = [[page]].[[id]]))`

// mapImportedPeoplePairs makes every pair's records (stand-in to member)
// the member's at once: each table is read once for all the pairs, by the
// pairs' stand-ins, through what the workspace kept of them where that is
// indexed. Done a pair at a time, the pairing's finish read the workspace's
// pages, versions and reactions again for each person, all in its one write
// (2026-12-02).
func mapImportedPeoplePairs(app core.App, workspaceID string, pairs map[string]string) error {
	if len(pairs) == 0 {
		return nil
	}
	encoded, err := json.Marshal(pairs)
	if err != nil {
		return err
	}
	params := dbx.Params{"workspaceId": workspaceID, "pairs": string(encoded)}
	sources := `(SELECT [[key]] FROM json_each({:pairs}))`
	// The member a stand-in's column names is paired with.
	target := func(column string) string {
		return `(SELECT [[pair]].[[value]] FROM json_each({:pairs}) AS [[pair]] WHERE [[pair]].[[key]] = ` + column + `)`
	}
	comments := `SELECT [[id]] FROM {{leafen_comments}} WHERE [[workspace_id]] = {:workspaceId}`
	inWorkspace := `EXISTS (SELECT 1 FROM {{leafen_blocks}} AS [[block]]
		WHERE [[block]].[[id]] = {{leafen_notion_imported_block_authors}}.[[block_id]] AND [[block]].[[workspace_id]] = {:workspaceId})`
	pages := []string{}
	if err := app.DB().NewQuery(`
		SELECT DISTINCT [[comment]].[[page_id]] FROM {{leafen_imported_comment_authors}} AS [[kept]]
		JOIN {{leafen_comments}} AS [[comment]] ON [[comment]].[[id]] = [[kept]].[[comment_id]]
		WHERE [[kept]].[[source_id]] IN ` + sources + ` AND [[comment]].[[workspace_id]] = {:workspaceId}
	`).Bind(params).Column(&pages); err != nil {
		return err
	}
	for _, statement := range []string{
		// A reaction they and the member both gave stays once.
		`UPDATE OR IGNORE {{leafen_page_reactions}} SET [[user_id]] = ` + target("{{leafen_page_reactions}}.[[user_id]]") + `
			WHERE [[workspace_id]] = {:workspaceId} AND [[user_id]] IN ` + sources,
		`DELETE FROM {{leafen_page_reactions}} WHERE [[workspace_id]] = {:workspaceId} AND [[user_id]] IN ` + sources,
		`UPDATE OR IGNORE {{leafen_comment_reactions}} SET [[user_id]] = ` + target("{{leafen_comment_reactions}}.[[user_id]]") + `
			WHERE [[user_id]] IN ` + sources + ` AND [[comment_id]] IN (` + comments + `)`,
		`DELETE FROM {{leafen_comment_reactions}} WHERE [[user_id]] IN ` + sources + ` AND [[comment_id]] IN (` + comments + `)`,
		`UPDATE {{leafen_pages}} SET [[created_by]] = (SELECT ` + target("[[authors]].[[created_source]]") + `
				FROM {{leafen_notion_imported_authors}} AS [[authors]] WHERE [[authors]].[[page_id]] = {{leafen_pages}}.[[id]])
			WHERE [[workspace]] = {:workspaceId} AND [[id]] IN (SELECT [[page_id]] FROM {{leafen_notion_imported_authors}}
				WHERE [[workspace_id]] = {:workspaceId} AND [[created_source]] IN ` + sources + `)`,
		`UPDATE {{leafen_pages}} SET [[last_edited_by]] = (SELECT ` + target("[[authors]].[[edited_source]]") + `
				FROM {{leafen_notion_imported_authors}} AS [[authors]] WHERE [[authors]].[[page_id]] = {{leafen_pages}}.[[id]])
			WHERE [[id]] IN (SELECT [[authors]].[[page_id]] FROM {{leafen_notion_imported_authors}} AS [[authors]]
				JOIN {{leafen_pages}} AS [[page]] ON [[page]].[[id]] = [[authors]].[[page_id]]
				WHERE [[authors]].[[workspace_id]] = {:workspaceId} AND [[authors]].[[edited_source]] IN ` + sources + `
					AND [[page]].[[workspace]] = {:workspaceId} AND ` + importedPersonEditStandsSQL + `)`,
		`UPDATE {{leafen_notion_imported_authors}} SET
			[[created_source]] = CASE WHEN [[created_source]] IN ` + sources + ` THEN '' ELSE [[created_source]] END,
			[[edited_source]] = CASE WHEN [[edited_source]] IN ` + sources + ` THEN '' ELSE [[edited_source]] END
			WHERE [[workspace_id]] = {:workspaceId} AND ([[created_source]] IN ` + sources + ` OR [[edited_source]] IN ` + sources + `)`,
		`DELETE FROM {{leafen_notion_imported_authors}}
			WHERE [[workspace_id]] = {:workspaceId} AND [[created_source]] = '' AND [[edited_source]] = ''`,
		`UPDATE {{leafen_blocks}} SET [[last_edited_by]] = (SELECT ` + target("[[authors]].[[edited_source]]") + `
				FROM {{leafen_notion_imported_block_authors}} AS [[authors]] WHERE [[authors]].[[block_id]] = {{leafen_blocks}}.[[id]])
			WHERE [[id]] IN (SELECT [[authors]].[[block_id]] FROM {{leafen_notion_imported_block_authors}} AS [[authors]]
				JOIN {{leafen_blocks}} AS [[block]] ON [[block]].[[id]] = [[authors]].[[block_id]]
				WHERE [[authors]].[[edited_source]] IN ` + sources + ` AND [[block]].[[workspace_id]] = {:workspaceId}
					AND ` + importedBlockEditStandsSQL + `)`,
		`UPDATE {{leafen_blocks}} SET [[created_by]] = (SELECT ` + target("[[authors]].[[created_source]]") + `
				FROM {{leafen_notion_imported_block_authors}} AS [[authors]] WHERE [[authors]].[[block_id]] = {{leafen_blocks}}.[[id]])
			WHERE [[workspace_id]] = {:workspaceId} AND [[id]] IN (SELECT [[block_id]] FROM {{leafen_notion_imported_block_authors}}
				WHERE [[created_source]] IN ` + sources + `)`,
		`DELETE FROM {{leafen_notion_imported_block_authors}}
			WHERE ([[created_source]] IN ` + sources + ` OR [[edited_source]] IN ` + sources + `)
				AND ([[created_source]] = '' OR [[created_source]] IN ` + sources + `)
				AND ([[edited_source]] = '' OR [[edited_source]] IN ` + sources + `) AND ` + inWorkspace,
		`UPDATE {{leafen_notion_imported_block_authors}} SET
			[[created_source]] = CASE WHEN [[created_source]] IN ` + sources + ` THEN '' ELSE [[created_source]] END,
			[[edited_source]] = CASE WHEN [[edited_source]] IN ` + sources + ` THEN '' ELSE [[edited_source]] END
			WHERE ([[created_source]] IN ` + sources + ` OR [[edited_source]] IN ` + sources + `) AND ` + inWorkspace,
		`UPDATE {{leafen_comments}} SET [[author_id]] = (SELECT ` + target("[[kept]].[[source_id]]") + `
				FROM {{leafen_imported_comment_authors}} AS [[kept]] WHERE [[kept]].[[comment_id]] = {{leafen_comments}}.[[id]])
			WHERE [[workspace_id]] = {:workspaceId} AND [[id]] IN (SELECT [[comment_id]] FROM {{leafen_imported_comment_authors}}
				WHERE [[source_id]] IN ` + sources + `)`,
		`DELETE FROM {{leafen_imported_comment_authors}} WHERE [[source_id]] IN ` + sources + ` AND [[comment_id]] IN (` + comments + `)`,
		`UPDATE {{leafen_page_history_versions}} SET [[actor_id]] = ` + target("{{leafen_page_history_versions}}.[[actor_id]]") + `
			WHERE [[workspace_id]] = {:workspaceId} AND [[actor_id]] IN ` + sources,
	} {
		if _, err := app.DB().NewQuery(statement).Bind(params).Execute(); err != nil {
			return err
		}
	}
	// Open comment panels read the comments again.
	for _, pageID := range pages {
		if err := advanceCommentPageRevision(app, pageID); err != nil {
			return err
		}
	}
	return nil
}
