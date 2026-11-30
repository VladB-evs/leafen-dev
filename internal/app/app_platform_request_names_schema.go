package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A request for an app keeps the app's name as it was asked for
// (app_platform_install_requests.go), so one whose app has since left the
// app lists still says what was asked. A request waiting from before takes
// the name its notice to the administrators carried.
func ensureNativeAppRequestNamesSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_app_requests}}
		ADD COLUMN [[app_name]] TEXT NOT NULL DEFAULT ''`).Execute(); err != nil {
		return err
	}
	if _, err := app.DB().NewQuery(`UPDATE {{leafen_app_requests}} SET [[app_name]] = COALESCE((
			SELECT json_object('en', [[notice]].[[title]]) FROM {{leafen_notifications}} [[notice]]
			WHERE [[notice]].[[page_id]] = 'app:request:' || {{leafen_app_requests}}.[[id]] LIMIT 1
		), '') WHERE [[status]] = 'pending'`).Execute(); err != nil {
		return err
	}
	return validateNativeAppRequestNamesSchema(app)
}

func validateNativeAppRequestNamesSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_app_requests')
		WHERE [[name]] = 'app_name' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
