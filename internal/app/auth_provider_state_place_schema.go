package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 905 keeps the place a browser sign-in through Google or OIDC
// started from with its request (auth_provider_place.go), which the
// provider's return hands back to the sign-in's page. Requests made before
// it have none and come back home, as they did.

func ensureNativeAuthProviderStatePlaceSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_auth_provider_states}}
		ADD COLUMN [[return_place]] TEXT NOT NULL DEFAULT ''`).Execute(); err != nil {
		return err
	}
	return validateNativeAuthProviderStatePlaceSchema(app)
}

func validateNativeAuthProviderStatePlaceSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_auth_provider_states')
		WHERE [[name]] = 'return_place' AND [[notnull]] = 1`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
