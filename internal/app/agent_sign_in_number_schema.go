package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 892 keeps, on a request to be signed in by an agent, the hash
// of the number its approval gave and how many wrong numbers its screen
// sent (agent_sign_in_number.go). Requests approved before it have no
// number: none can be entered for them, and they run out as they would.

func ensureNativeAgentSignInNumberSchema(app core.App) error {
	for _, column := range []string{
		`ADD COLUMN [[number_hash]] TEXT NOT NULL DEFAULT ''`,
		`ADD COLUMN [[number_misses]] INTEGER NOT NULL DEFAULT 0 CHECK ([[number_misses]] >= 0)`,
	} {
		if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_agent_sign_in_requests}} ` + column).Execute(); err != nil {
			return err
		}
	}
	return validateNativeAgentSignInNumberSchema(app)
}

func validateNativeAgentSignInNumberSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_agent_sign_in_requests')
		WHERE [[name]] IN ('number_hash', 'number_misses') AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 2 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
