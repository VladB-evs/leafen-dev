package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A page of a wiki sits where its row does in the wiki (wiki_parent_schema.go):
// moving it under another page of the wiki, or to the wiki's top, changes its
// row's place, not its page's parent, which stays its data source. The
// sidebar's change feed (page_list_changes_schema.go) takes that move as a
// page's move: the page with the pages under it, which an open sidebar reads
// again (pagesUnder), as their access follows the page — moved under a page
// shared with someone, the wiki's pages under it come into their sidebar with
// it, and leave with it. Its page's own triggers saw only its new place
// among the pages beside it, and the pages under it came only when the whole
// list was read again (2026-12-02).

const wikiPagePlaceChangeTrigger = "leafen_page_list_changes_wiki_page_place"

var wikiPagePlaceChangeTriggerSQL = "CREATE TRIGGER IF NOT EXISTS `" + wikiPagePlaceChangeTrigger + "` " +
	"AFTER UPDATE OF `subitem_parent_id` ON `leafen_database_rows` " +
	"WHEN NEW.`subitem_parent_id` IS NOT OLD.`subitem_parent_id` " +
	"AND EXISTS (SELECT 1 FROM `leafen_data_sources` WHERE `id` = NEW.`data_source_id` AND `wiki` = 1) BEGIN " +
	"UPDATE `leafen_workspace_content_revisions` SET `page_list_revision` = `page_list_revision` + 1 " +
	"WHERE `workspace_id` = (SELECT `workspace` FROM `leafen_pages` WHERE `id` = NEW.`id`); " +
	"UPDATE `leafen_page_list_change_sequence` SET `seq` = `seq` + 1 WHERE `singleton` = 'pages'; " +
	"INSERT INTO `leafen_page_list_changes` (`workspace_id`, `page_id`, `seq`, `subtree_seq`) " +
	"SELECT `changed_workspace`.`id`, NEW.`id`, `sequence`.`seq`, `sequence`.`seq` " +
	"FROM `leafen_page_list_change_sequence` `sequence` " +
	"JOIN `leafen_pages` `moved_page` ON `moved_page`.`id` = NEW.`id` " +
	"JOIN `leafen_workspaces` `changed_workspace` ON `changed_workspace`.`id` = `moved_page`.`workspace` " +
	"AND `changed_workspace`.`deletion_job_id` = '' " +
	"WHERE `sequence`.`singleton` = 'pages' " +
	"ON CONFLICT (`workspace_id`, `page_id`) DO UPDATE SET `seq` = excluded.`seq`, " +
	"`subtree_seq` = MAX(`subtree_seq`, excluded.`subtree_seq`); END"

func ensureNativeWikiPagePlaceChangesSchema(app core.App) error {
	if _, err := app.DB().NewQuery(wikiPagePlaceChangeTriggerSQL).Execute(); err != nil {
		return err
	}
	return validateNativeWikiPagePlaceChangesSchema(app)
}

func validateNativeWikiPagePlaceChangesSchema(app core.App) error {
	var triggers int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM {{sqlite_master}} WHERE [[type]] = 'trigger'
		AND [[tbl_name]] = 'leafen_database_rows' AND [[name]] = '` + wikiPagePlaceChangeTrigger + `'`).Row(&triggers); err != nil {
		return err
	}
	if triggers != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
