package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The sidebar lists a page's links to pages under it (sidebar_page_links.go),
// so its change feed takes the page holding one whose links change: a link
// added, changed, moved or removed, and a sub-page's block moving among them.
// It bumps the workspace's page list revision, as a database block's change
// does.

const sidebarPageLinkTriggerCount = 4

func sidebarPageLinkMarkSQL(row string) string {
	return "UPDATE `leafen_workspace_content_revisions` SET `page_list_revision` = `page_list_revision` + 1 " +
		"WHERE `workspace_id` = " + row + ".`workspace_id`; " +
		"UPDATE `leafen_page_list_change_sequence` SET `seq` = `seq` + 1 WHERE `singleton` = 'pages'; " +
		"INSERT INTO `leafen_page_list_changes` (`workspace_id`, `page_id`, `seq`, `subtree_seq`) " +
		"SELECT `changed_workspace`.`id`, " + row + ".`page_id`, `sequence`.`seq`, 0 " +
		"FROM `leafen_page_list_change_sequence` `sequence` " +
		"JOIN `leafen_workspaces` `changed_workspace` ON `changed_workspace`.`id` = " + row + ".`workspace_id` " +
		"AND `changed_workspace`.`deletion_job_id` = '' " +
		"WHERE `sequence`.`singleton` = 'pages' " +
		"ON CONFLICT (`workspace_id`, `page_id`) DO UPDATE SET `seq` = excluded.`seq`, " +
		"`subtree_seq` = MAX(`subtree_seq`, excluded.`subtree_seq`);"
}

func ensureNativeSidebarPageLinkChangesSchema(app core.App) error {
	statements := []string{
		"CREATE TRIGGER IF NOT EXISTS `leafen_sidebar_page_link_insert` AFTER INSERT ON `leafen_blocks` " +
			"WHEN NEW.`type` = 'link_to_page' BEGIN " + sidebarPageLinkMarkSQL("NEW") + " END",
		"CREATE TRIGGER IF NOT EXISTS `leafen_sidebar_page_link_update` AFTER UPDATE ON `leafen_blocks` " +
			"WHEN (NEW.`type` = 'link_to_page' OR OLD.`type` = 'link_to_page') AND (NEW.`type` IS NOT OLD.`type` " +
			"OR NEW.`content` IS NOT OLD.`content` OR NEW.`parent_id` IS NOT OLD.`parent_id` " +
			"OR NEW.`position` IS NOT OLD.`position` OR NEW.`page_id` IS NOT OLD.`page_id`) BEGIN " +
			sidebarPageLinkMarkSQL("NEW") + " " + sidebarPageLinkMarkSQL("OLD") + " END",
		"CREATE TRIGGER IF NOT EXISTS `leafen_sidebar_page_link_delete` AFTER DELETE ON `leafen_blocks` " +
			"WHEN OLD.`type` = 'link_to_page' BEGIN " + sidebarPageLinkMarkSQL("OLD") + " END",
		"CREATE TRIGGER IF NOT EXISTS `leafen_sidebar_page_link_sub_page` AFTER UPDATE OF `parent_id`, `position` ON `leafen_blocks` " +
			"WHEN NEW.`type` = 'child_page' AND (NEW.`parent_id` IS NOT OLD.`parent_id` OR NEW.`position` IS NOT OLD.`position`) " +
			"AND EXISTS (SELECT 1 FROM `leafen_blocks` `link` INDEXED BY `idx_leafen_blocks_search_projection` " +
			"WHERE `link`.`page_id` = NEW.`page_id` AND `link`.`type` = 'link_to_page') BEGIN " + sidebarPageLinkMarkSQL("NEW") + " END",
	}
	for _, statement := range statements {
		if _, err := app.DB().NewQuery(statement).Execute(); err != nil {
			return err
		}
	}
	return validateNativeSidebarPageLinkChangesSchema(app)
}

func validateNativeSidebarPageLinkChangesSchema(app core.App) error {
	var triggers int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM {{sqlite_master}} WHERE [[type]] = 'trigger'
		AND [[tbl_name]] = 'leafen_blocks' AND [[name]] IN ('leafen_sidebar_page_link_insert', 'leafen_sidebar_page_link_update',
			'leafen_sidebar_page_link_delete', 'leafen_sidebar_page_link_sub_page')`).Row(&triggers); err != nil {
		return err
	}
	if triggers != sidebarPageLinkTriggerCount {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
