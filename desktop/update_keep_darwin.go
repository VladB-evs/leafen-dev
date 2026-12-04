//go:build darwin && !ios

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// What the Mac's version switch copies (update_helper.go): the app for the
// helper to run from, and the data as the old version left it.
//
// The helper runs from a whole copy of the app. macOS ends a program of a
// signed and notarized app at once when it runs outside its bundle: the
// signature names the bundle's Info.plist and sealed files. A helper that was
// the program alone never ran (2026-12-04, every published build: SIGKILL
// before its first instruction), the version stayed ready, and every start
// of the app handed off to it again and ended — the app never opened.

const (
	// updateHelperCopy is the folder the helper's copy of the app is in.
	updateHelperCopy = "update-helper"
	// updateKeptMark says the data copy beside the old app is whole.
	updateKeptMark = "data.complete"
	// The data folder's entries the switch neither copies nor puts back: the
	// updates themselves, and the backups, which only ever gain files and
	// may be large.
	updateBackupsFolder = "backups"
)

// copyAppForHelper copies the whole installed app beside the updates for
// the helper to run from, answering its program there. On the app's own disk
// the copy is a clone, taking no room until one of the two changes.
func copyAppForHelper(dir, bundle, program string) (string, error) {
	into := filepath.Join(dir, updateHelperCopy)
	_ = os.RemoveAll(into)
	if err := os.MkdirAll(into, 0o700); err != nil {
		return "", err
	}
	copied := filepath.Join(into, filepath.Base(bundle))
	if err := cloneOrCopy(bundle, copied); err != nil {
		_ = os.RemoveAll(into)
		return "", err
	}
	return filepath.Join(copied, "Contents", "MacOS", program), nil
}

// cloneOrCopy copies a file or folder: as an APFS clone where it can, file
// by file otherwise (another disk or file system).
func cloneOrCopy(from, to string) error {
	if err := unix.Clonefile(from, to, unix.CLONE_NOFOLLOW); err == nil {
		return nil
	}
	_ = os.RemoveAll(to)
	if err := copyTree(from, to); err != nil {
		_ = os.RemoveAll(to)
		return err
	}
	return nil
}

// keptOutOfSwitch says whether a data folder entry stays out of the copy and
// out of putting it back.
func keptOutOfSwitch(name string) bool {
	return name == updatesFolder || name == updateBackupsFolder
}

// keepData copies the data as the old version left it into keep: every
// entry of the data folder but the updates and the backups, so whatever the
// new version changes as it brings the data up to date — the database, the
// files, the settings beside them — comes back whole.
func keepData(data, keep string) error {
	entries, err := os.ReadDir(data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(keep, 0o700); err != nil {
		return err
	}
	for _, entry := range entries {
		if keptOutOfSwitch(entry.Name()) {
			continue
		}
		if err := cloneOrCopy(filepath.Join(data, entry.Name()), filepath.Join(keep, entry.Name())); err != nil {
			return fmt.Errorf("couldn't keep %s: %w", entry.Name(), err)
		}
	}
	return os.WriteFile(filepath.Join(filepath.Dir(keep), updateKeptMark), []byte("ok"), 0o600)
}

// dataKeptWhole says whether a switch's data copy was finished.
func dataKeptWhole(keep string) bool {
	_, err := os.Stat(filepath.Join(filepath.Dir(keep), updateKeptMark))
	return err == nil
}

// restoreData puts the kept data back: what the new version left goes
// aside (into aside) and the copy takes its place. The new version never
// answered, so nobody worked in what goes aside.
func restoreData(data, keep, aside string) error {
	kept, err := os.ReadDir(keep)
	if err != nil {
		return err
	}
	current, err := os.ReadDir(data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(aside, 0o700); err != nil {
		return err
	}
	var failed error
	for _, entry := range current {
		if keptOutOfSwitch(entry.Name()) {
			continue
		}
		path := filepath.Join(data, entry.Name())
		if moveAside(path, filepath.Join(aside, entry.Name())) != nil {
			if err := os.RemoveAll(path); err != nil {
				failed = err
			}
		}
	}
	for _, entry := range kept {
		if err := moveAside(filepath.Join(keep, entry.Name()), filepath.Join(data, entry.Name())); err != nil {
			failed = err
		}
	}
	return failed
}
