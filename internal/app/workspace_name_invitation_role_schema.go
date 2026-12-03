package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 896 keeps, on an invitation by name, whether it brings a
// restricted member, as an emailed invitation keeps it
// (workspace_name_invitations.go). Invitations made before it bring a member,
// as they did.

func ensureNativeNameInvitationRoleSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_workspace_name_invitations}}
		ADD COLUMN [[restricted]] INTEGER NOT NULL DEFAULT 0 CHECK ([[restricted]] IN (0, 1))`).Execute(); err != nil {
		return err
	}
	return validateNativeNameInvitationRoleSchema(app)
}

func validateNativeNameInvitationRoleSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_workspace_name_invitations')
		WHERE [[name]] = 'restricted' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
