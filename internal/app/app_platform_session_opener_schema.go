package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// ensureNativeAppSessionOpenerSchema keeps on each app token the connection
// whose key opened its session, "" for the person's screen
// (app_platform_session_opener.go). Tokens made before keep none and end
// within ten minutes.
func ensureNativeAppSessionOpenerSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_app_delegations}}
		ADD COLUMN [[opened_by_connection]] TEXT NOT NULL DEFAULT ''`).Execute(); err != nil {
		return err
	}
	return validateNativeAppSessionOpenerSchema(app)
}

func validateNativeAppSessionOpenerSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_app_delegations')
		WHERE [[name]] = 'opened_by_connection' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
