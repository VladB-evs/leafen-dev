package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Strict mode for one organization (docs/app-platform.md 7): beside the
// server's switch, an administrator may put just some organizations' apps
// under it — their frames reach outside only through the relay, which
// records what it sends.

// appTenancyStrictRead says the organization alone is under strict mode;
// err is that not read.
func appTenancyStrictRead(app core.App, tenancy string) (bool, error) {
	var count int
	_, err := queryRow(app.DB().NewQuery(`SELECT COUNT(*) FROM {{leafen_app_strict_tenancies}} WHERE [[tenancy_key]] = {:tenancy}`).
		Bind(dbx.Params{"tenancy": tenancy}), &count)
	return count > 0, err
}

// appTenancyStrict is appTenancyStrictRead for what an app may reach: as
// strict when it can't be read, as appStrictFor takes the server's switch.
func appTenancyStrict(app core.App, tenancy string) bool {
	strict, err := appTenancyStrictRead(app, tenancy)
	return err != nil || strict
}

// appStrictFor says an organization's apps are under strict mode: the
// server's or its own, either taken as on when it can't be read.
func appStrictFor(app core.App, tenancy string) bool {
	// dropped read: unread, strict mode is taken as on, the safe side
	if settings, err := loadAppPlatformSettings(app); err != nil || settings.StrictNetwork {
		return true
	}
	return tenancy != "" && appTenancyStrict(app, tenancy)
}
