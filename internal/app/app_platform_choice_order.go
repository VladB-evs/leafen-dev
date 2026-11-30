package app

import (
	"cmp"
	"slices"
)

// sortChosenAppsFirst puts the apps a person may use in their one order:
// those an administrator or a person installed, in the order they did, then
// those Leafen installed itself. The first app for a format is the one a
// file of it opens in and "새 문서" starts it with, so one someone chose
// stands before the one Leafen put there at first, which stays under
// "이 앱으로 열기".
func sortChosenAppsFirst(installs []storedAppInstall) {
	slices.SortStableFunc(installs, func(left, right storedAppInstall) int {
		// One Leafen installed carries no installer.
		return cmp.Compare(boolInt(left.InstalledBy == ""), boolInt(right.InstalledBy == ""))
	})
}
