//go:build !leafen_noapps

package app

import (
	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// appInstalledBefore is whether a package's app is already here, before
// this install: an update. A package not read is answered by the install
// itself; installs not read are err, never a first install.
func appInstalledBefore(app core.App, packageHash string) (bool, error) {
	_, manifest, err := loadAppPackage(app, packageHash)
	if err != nil {
		return false, refusedUnlessStorage(nil, err)
	}
	existing, err := loadAppInstalls(app, "[[app_id]] = {:appId}", dbx.Params{"appId": manifest.ID})
	return len(existing) > 0, err
}
