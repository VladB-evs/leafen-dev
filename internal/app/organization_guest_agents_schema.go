package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The organization's key policy says whether guests' agents may connect
// (organizationUserKeyPolicy.GuestAgents, agent_guest_reach.go): on unless
// its administrator turns them off, so an organization with a policy saved
// before keeps them on too.
func ensureNativeOrganizationGuestAgentsSchema(app core.App) error {
	if _, err := app.DB().NewQuery(`ALTER TABLE {{leafen_organization_user_key_policies}}
		ADD COLUMN [[guest_agents]] INTEGER NOT NULL DEFAULT 1 CHECK ([[guest_agents]] IN (0, 1))`).Execute(); err != nil {
		return err
	}
	return validateNativeOrganizationGuestAgentsSchema(app)
}

func validateNativeOrganizationGuestAgentsSchema(app core.App) error {
	var columns int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM pragma_table_info('leafen_organization_user_key_policies')
		WHERE [[name]] = 'guest_agents' AND [[notnull]] = 1 AND [[dflt_value]] = '1'`).Row(&columns); err != nil {
		return err
	}
	if columns != 1 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
