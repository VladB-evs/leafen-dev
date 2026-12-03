package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 909 lets the page holding a private page's sharing set its
// owner's role there (page_private_owner_role.go), on the row that holds a
// teamspace page's groups' roles: a private page's row names the owner it
// holds for, '' on every teamspace page's row, so a page that changes hands
// leaves the role its former owner had.

func ensureNativePrivatePageOwnerRoleSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_page_teamspace_roles}}
		ADD COLUMN [[private_owner_id]] TEXT NOT NULL DEFAULT ''`).Execute(); err != nil {
		return err
	}
	return validateNativePrivatePageOwnerRoleSchema(app)
}

func validateNativePrivatePageOwnerRoleSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_page_teamspace_roles')
		WHERE [[name]] = 'private_owner_id' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
