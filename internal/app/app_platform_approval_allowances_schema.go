package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The approvals' readable fields and the hour a person may allow an action
// for (app_platform_approval_allowances.go).

// appOverseen says the administrator oversees the organization's apps:
// every action asks, and nothing is allowed for an hour.
func appOverseen(app core.App, tenancy string) bool {
	var count int
	_, err := queryRow(app.DB().NewQuery(`SELECT COUNT(*) FROM {{leafen_app_oversight}} WHERE [[tenancy_key]] = {:tenancy}`).
		Bind(dbx.Params{"tenancy": tenancy}), &count)
	// dropped read: unread, the organization is taken as overseen — its apps
	// ask a person before acting, the safe side, until it reads again.
	return err != nil || count > 0
}
