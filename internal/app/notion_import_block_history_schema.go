package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 906 keeps beside a staged Notion block when Notion made it and
// last changed it (notion_import_block_stamps.go), which the blocks the
// import makes take last. Imports staged before it have none, and their
// blocks keep the import's times, as they did.

func ensureNativeNotionImportBlockHistorySchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_notion_import_sources}}
		ADD COLUMN [[history]] TEXT NOT NULL DEFAULT ''`).Execute(); err != nil {
		return err
	}
	return validateNativeNotionImportBlockHistorySchema(app)
}

func validateNativeNotionImportBlockHistorySchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_notion_import_sources')
		WHERE [[name]] = 'history' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
