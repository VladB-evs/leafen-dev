package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 893 keeps, on a teamspace's member, the role they have on its
// pages when it is higher than the teamspace's members have
// (teamspace_member_page_roles.go): '' for one who has the teamspace's.

func ensureNativeTeamspaceMemberPageRoleSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_teamspace_members}} ADD COLUMN [[page_role]] TEXT NOT NULL DEFAULT ''
		CHECK ([[page_role]] IN ('', 'view', 'comment', 'edit', 'full_access'))`).Execute(); err != nil {
		return err
	}
	return validateNativeTeamspaceMemberPageRoleSchema(app)
}

func validateNativeTeamspaceMemberPageRoleSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_teamspace_members')
		WHERE [[name]] = 'page_role' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
