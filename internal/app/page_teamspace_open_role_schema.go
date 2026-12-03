package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 904 lets a page of an open teamspace hold, beside its owners'
// and members' roles, the access everyone else in the workspace has on it
// (page_teamspace_open_role.go): '' is the teamspace's, as every page held
// before it keeps; 'none' is only those invited.

func ensureNativePageTeamspaceOpenRoleSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_page_teamspace_roles}}
		ADD COLUMN [[open_role]] TEXT NOT NULL DEFAULT ''
		CHECK ([[open_role]] IN ('', 'none', 'view', 'comment', 'edit', 'full_access'))`).Execute(); err != nil {
		return err
	}
	return validateNativePageTeamspaceOpenRoleSchema(app)
}

func validateNativePageTeamspaceOpenRoleSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_page_teamspace_roles')
		WHERE [[name]] = 'open_role' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
