package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 900 gives an API token connection's token an end
// (organization_key_policy_tokens.go): where the workspace's organization
// holds keys to fewer days, its token is made, and made again, ending within
// them. 0 is a token that doesn't end, as Notion's doesn't: those made before,
// and those of workspaces without such a policy.

func ensureNativeInternalConnectionExpirySchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_notion_internal_connections}}
		ADD COLUMN [[expires_at]] INTEGER NOT NULL DEFAULT 0 CHECK ([[expires_at]] >= 0)`).Execute(); err != nil {
		return err
	}
	return validateNativeInternalConnectionExpirySchema(app)
}

func validateNativeInternalConnectionExpirySchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_notion_internal_connections')
		WHERE [[name]] = 'expires_at' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
