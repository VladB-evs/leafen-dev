package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 897 keeps, on an agent's request to connect, the life its person
// chose for the key as they allowed it on Leafen's screen
// (mcp_device_connection_screen.go): the key is made later, at the agent's
// poll, and lives those days within its organizations' (mcp_token_lifetime.go).
// 0 is the default life; requests allowed before it keep that.

func ensureNativeDeviceConnectionKeyDaysSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_mcp_device_connections}}
		ADD COLUMN [[key_days]] INTEGER NOT NULL DEFAULT 0 CHECK ([[key_days]] >= 0)`).Execute(); err != nil {
		return err
	}
	return validateNativeDeviceConnectionKeyDaysSchema(app)
}

func validateNativeDeviceConnectionKeyDaysSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_mcp_device_connections')
		WHERE [[name]] = 'key_days' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
