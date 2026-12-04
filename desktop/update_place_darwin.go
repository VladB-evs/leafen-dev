//go:build darwin && !ios

package main

import (
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"

	"leafen.org/leafen/internal/app"
)

// Where the Mac app runs decides whether it can switch versions itself: the
// switch renames the app's bundle in its folder (update_helper.go swapInto).
// An app opened straight from its disk image, or one macOS runs from a
// read-only copy of its own (App Translocation: a downloaded app opened
// before it was moved), can't be renamed, nor one in a folder this macOS user
// can't change (a standard user's /Applications). Such an app fetches no new
// version — it could only give it up after the download — and doesn't take
// up one another copy of the app fetched for the same data; the band says
// why instead (web AppUpdateNotice).

const (
	// placeReadOnly: the app runs from a disk image or a translocated copy;
	// moving it to Applications lets it update.
	placeReadOnly = "read-only"
	// placeLocked: this user can't change the folder the app is in.
	placeLocked = "locked"
	// updateEventUnswitchable tells the window a newer version is out that
	// this app can't switch to where it runs.
	updateEventUnswitchable = "leafen:update-unswitchable"
)

// UnswitchableUpdate is a newer version the list names that this app can't
// switch to where it runs: why (Place), and its release page, for the person
// to take it by hand.
type UnswitchableUpdate struct {
	Version  string `json:"version"`
	Security bool   `json:"security"`
	Place    string `json:"place"`
	NotesURL string `json:"notesUrl"`
}

// switchPlace says why an app installed at target can't be switched where it
// is, or "" when it can.
func switchPlace(target string) string {
	folder := filepath.Dir(target)
	if strings.Contains(target, "/AppTranslocation/") {
		return placeReadOnly
	}
	stat := unix.Statfs_t{}
	if unix.Statfs(folder, &stat) == nil && stat.Flags&unix.MNT_RDONLY != 0 {
		return placeReadOnly
	}
	if err := unix.Access(folder, unix.W_OK); err != nil {
		if errors.Is(err, unix.EROFS) {
			return placeReadOnly
		}
		if errors.Is(err, unix.EACCES) || errors.Is(err, unix.EPERM) {
			return placeLocked
		}
	}
	return ""
}

// runningPlace says why this app can't be switched where it runs, or "".
func runningPlace() string {
	target, err := installedApp()
	if err != nil {
		return ""
	}
	return switchPlace(target)
}

// Unswitchable is the newer version out that this app can't switch to where
// it runs, or nil.
func (updater *Updater) Unswitchable() *UnswitchableUpdate {
	updater.mu.Lock()
	defer updater.mu.Unlock()
	return updater.unswitchable
}

// cannotSwitch keeps a newer version this app can't switch to where it runs
// and tells the window, when it is not the one already told.
func (updater *Updater) cannotSwitch(release *app.DesktopRelease, place string) {
	unswitchable := &UnswitchableUpdate{Version: release.Version, Security: release.Security, Place: place, NotesURL: release.NotesURL}
	updater.mu.Lock()
	same := updater.unswitchable != nil && *updater.unswitchable == *unswitchable
	updater.unswitchable = unswitchable
	desktop := updater.app
	updater.mu.Unlock()
	if !same && desktop != nil {
		desktop.Event.Emit(updateEventUnswitchable, unswitchable)
	}
}

// OpenDownload opens the release page of the newer version this app can't
// switch to, for the person to install it by hand.
func (updater *Updater) OpenDownload() error {
	unswitchable := updater.Unswitchable()
	if unswitchable == nil {
		return nil
	}
	return updater.openURL(unswitchable.NotesURL)
}
