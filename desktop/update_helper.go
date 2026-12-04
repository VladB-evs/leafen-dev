//go:build darwin && !ios

package main

import (
	"errors"
	"flag"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"leafen.org/leafen/internal/app"
)

// runUpdateHelper switches the Mac app to the staged version once the app
// with the given process has ended (updater_darwin.go): it keeps a copy of
// the data — also outside the data folder (update_copy_darwin.go) — and the
// old app, puts the new app in place, starts it and waits for it to come up.
// Whatever stops the switch — the data not copied, the new
// app not put in place, the new version not coming up or its data update
// failing — the old app and its data come back, the version is skipped and
// the old app starts, so a start the person asked for is never lost. With
// --watch it waits on a version already switched to whose first helper ended
// before it came up, the same way. It runs from its own whole copy of the app
// (update_keep_darwin.go), one helper at a time.
func runUpdateHelper(args []string) int {
	flags := flag.NewFlagSet("apply-update", flag.ContinueOnError)
	pid := flags.Int("pid", 0, "the app's process to wait for")
	background := flags.Bool("background", false, "start the app behind its window, as it was opened at login")
	target := flags.String("target", "", "the installed app, which starts again whatever happens")
	watch := flags.Bool("watch", false, "wait on the version the app already switched to")
	if flags.Parse(args) != nil || *pid <= 0 {
		return 2
	}
	dir, err := updatesDir()
	if err != nil {
		return 1
	}
	lock := holdHelperLock(dir)
	if lock == nil {
		// Another helper is switching; it starts the app once it is done.
		return 0
	}
	run := &updateSwitch{dir: dir, background: *background, lock: lock, target: *target}
	if *watch {
		return run.watch(*pid)
	}
	return run.switchVersions(*pid)
}

// updateSwitch is one helper's switch.
type updateSwitch struct {
	dir        string
	background bool
	lock       *os.File
	// target is where the app is installed: as the app handing off said,
	// else where it was when the version was fetched.
	target string
	staged *StagedUpdate
}

func (run *updateSwitch) switchVersions(pid int) int {
	// An app that hasn't ended keeps its version; the switch waits for the
	// next start.
	if !waitForExit(pid, 2*time.Minute) {
		_ = os.Remove(filepath.Join(run.dir, updateHandOff))
		switchLog(run.dir, "the app didn't end; nothing switched")
		return run.finish(false)
	}
	staged := &StagedUpdate{}
	if !readJSON(filepath.Join(run.dir, updateStagedFile), staged) {
		_ = os.Remove(filepath.Join(run.dir, updateHandOff))
		switchLog(run.dir, "no version is ready; the app starts again")
		return run.finish(true)
	}
	run.staged = staged
	if run.target == "" {
		run.target = staged.Target
	}
	switchLog(run.dir, "switching %s at %s to %s", staged.From, run.target, staged.Version)
	data, err := localDataDir()
	if err != nil {
		return run.notSwitched("the data folder wasn't found: " + err.Error())
	}
	// Only the last switch's copy is kept: the old app and the data as they
	// were before it, before the new version changes them.
	keep := filepath.Join(run.dir, "rollback", staged.From)
	_ = os.RemoveAll(filepath.Join(run.dir, "rollback"))
	keptData := filepath.Join(keep, "data")
	if err := keepData(data, keptData); err != nil {
		_ = os.RemoveAll(filepath.Join(run.dir, "rollback"))
		return run.notSwitched("the data couldn't be kept: " + err.Error())
	}
	// And outside the data folder, where an app uninstaller doesn't reach
	// (update_copy_darwin.go).
	keepOutside(run.dir, keptData, data, staged)
	old := filepath.Join(keep, filepath.Base(run.target))
	if err := swapInto(run.target, staged.Payload, old); err != nil {
		undoSwap(run.target, staged.Payload)
		return run.notSwitched("the new app couldn't be put in place: " + err.Error())
	}
	_ = os.Remove(filepath.Join(run.dir, updateStagedFile))
	_ = writeJSON(filepath.Join(run.dir, updatePendingHealth), staged)
	_ = os.Remove(filepath.Join(run.dir, "healthy-"+staged.Version))
	_ = os.Remove(filepath.Join(run.dir, "updating-"+staged.Version))
	started, ended, err := startInstalled(run.target, run.background)
	if err != nil {
		return run.rollBack(data, keep, "the new version didn't start: "+err.Error())
	}
	if cameUp(run.dir, staged.Version, func() bool {
		select {
		case <-ended:
			return true
		default:
			return false
		}
	}) {
		run.switched()
		return run.finish(false)
	}
	_ = started.Process.Kill()
	waitForExit(started.Process.Pid, 30*time.Second)
	return run.rollBack(data, keep, "the new version didn't start")
}

// watch waits on this version, which a switch put in place, as the helper
// that switched would have: a Mac shut down while the new version brought its
// data up to date ended that helper, and this start comes up or goes back.
func (run *updateSwitch) watch(pid int) int {
	pending := &StagedUpdate{}
	if !readJSON(filepath.Join(run.dir, updatePendingHealth), pending) || pending.Version != app.ReleaseVersion() {
		return run.finish(false)
	}
	run.staged = pending
	if run.target == "" {
		run.target = pending.Target
	}
	switchLog(run.dir, "watching %s, whose switch's helper ended before it came up", pending.Version)
	if cameUp(run.dir, pending.Version, func() bool { return !processAlive(pid) }) {
		run.switched()
		return run.finish(false)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	waitForExit(pid, 30*time.Second)
	data, err := localDataDir()
	if err != nil {
		abandonVersion(run.dir, pending.Version, "the new version didn't start")
		return run.finish(true)
	}
	return run.rollBack(data, filepath.Join(run.dir, "rollback", pending.From), "the new version didn't start")
}

// cameUp waits for a started version to say it came up: two minutes, and
// on while its server says it is bringing the data up to date
// (MarkUpdating), up to half an hour; ended says it has ended.
func cameUp(dir, version string, ended func() bool) bool {
	healthy := filepath.Join(dir, "healthy-"+version)
	updating := filepath.Join(dir, "updating-"+version)
	said := func() bool {
		_, err := os.Stat(healthy)
		return err == nil
	}
	began := time.Now()
	stillUpdating := func() bool {
		info, err := os.Stat(updating)
		return err == nil && time.Since(info.ModTime()) < updateProgressFresh && time.Since(began) < updateHealthWaitUpdating
	}
	for deadline := began.Add(updateHealthWait); time.Now().Before(deadline) || stillUpdating(); time.Sleep(time.Second) {
		if said() {
			return true
		}
		if ended() {
			return said()
		}
	}
	return said()
}

// switched clears what the switch waited with and its copy outside the
// data folder; the old app and data stay in the rollback folder until the
// next switch.
func (run *updateSwitch) switched() {
	version := run.staged.Version
	for _, name := range []string{"healthy-" + version, "updating-" + version, updatePendingHealth, updateHandOff} {
		_ = os.Remove(filepath.Join(run.dir, name))
	}
	_ = os.RemoveAll(filepath.Join(run.dir, version))
	dropOutside(run.dir, run.staged.From)
	switchLog(run.dir, "%s came up", version)
}

// notSwitched gives the version up before anything was switched; the old
// app, still in place with its data, starts again.
func (run *updateSwitch) notSwitched(reason string) int {
	dropOutside(run.dir, run.staged.From)
	abandonVersion(run.dir, run.staged.Version, reason)
	return run.finish(true)
}

// rollBack puts the old app and its data back after the new version didn't
// come up — what the new version left goes into failed-<version> until the
// next start — gives the version up and starts the old app. The copy outside
// the data folder goes once the data is back whole.
func (run *updateSwitch) rollBack(data, keep, reason string) int {
	version := run.staged.Version
	failed := filepath.Join(run.dir, "failed-"+version)
	_ = os.RemoveAll(failed)
	_ = os.MkdirAll(failed, 0o700)
	if err := restoreApp(run.target, filepath.Join(keep, filepath.Base(run.target)), filepath.Join(failed, filepath.Base(run.target))); err != nil {
		switchLog(run.dir, "the old app couldn't be put back: %v", err)
	}
	if keptData := filepath.Join(keep, "data"); dataKeptWhole(keptData) {
		if err := restoreData(data, keptData, filepath.Join(failed, "data")); err != nil {
			switchLog(run.dir, "the data couldn't all be put back: %v", err)
		} else {
			dropOutside(run.dir, run.staged.From)
		}
	} else {
		switchLog(run.dir, "no whole data copy to put back")
	}
	_ = os.Remove(filepath.Join(run.dir, "healthy-"+version))
	_ = os.Remove(filepath.Join(run.dir, "updating-"+version))
	abandonVersion(run.dir, version, reason)
	return run.finish(true)
}

// finish removes the helper's own copy of the app, lets the lock go and,
// when asked, starts the installed app — after the lock, so that start isn't
// taken for one made while a helper works.
func (run *updateSwitch) finish(start bool) int {
	removeOwnCopy(run.dir)
	_ = run.lock.Close()
	if start && run.target != "" {
		if _, _, err := startInstalled(run.target, run.background); err != nil {
			switchLog(run.dir, "couldn't start %s: %v", run.target, err)
		}
	}
	return 0
}

// waitForExit waits for a process to end, answering whether it did.
func waitForExit(pid int, limit time.Duration) bool {
	for deadline := time.Now().Add(limit); processAlive(pid); time.Sleep(200 * time.Millisecond) {
		if time.Now().After(deadline) {
			return false
		}
	}
	return true
}

// removeOwnCopy removes the helper's copy of the app it runs from; the app
// removes a copy left behind the next time it starts.
func removeOwnCopy(dir string) {
	executable, err := os.Executable()
	if err != nil {
		return
	}
	executable, _ = filepath.EvalSymlinks(executable)
	copied, err := filepath.EvalSymlinks(filepath.Join(dir, updateHelperCopy))
	if err == nil && strings.HasPrefix(executable, copied+string(os.PathSeparator)) {
		_ = os.RemoveAll(copied)
	}
}

// swapInto puts incoming in target's place and moves what was there to
// outgoing. Whatever has to be copied between disks is copied while the app
// is still whole: incoming goes beside target first, the switch itself is
// two renames in one folder, and the old app leaves after (2026-10-18: moved
// out first, a power cut while the new app was copied in from another disk
// left no app at all). When the last step fails, incoming is in place and
// what was there is still beside it.
func swapInto(target, incoming, outgoing string) error {
	coming, going := target+updateSiblingNew, target+updateSiblingOld
	_ = os.RemoveAll(coming)
	_ = os.RemoveAll(going)
	if err := moveAside(incoming, coming); err != nil {
		return err
	}
	if err := os.Rename(target, going); err != nil {
		_ = moveAside(coming, incoming)
		return err
	}
	if err := os.Rename(coming, target); err != nil {
		_ = os.Rename(going, target)
		_ = moveAside(coming, incoming)
		return err
	}
	return moveAside(going, outgoing)
}

// undoSwap puts the app that was at target back after swapInto failed:
// when its last step failed, the new app is in place and the old one beside
// it.
func undoSwap(target, incoming string) {
	going := target + updateSiblingOld
	if _, err := os.Stat(going); err != nil {
		return
	}
	if _, err := os.Stat(target); err == nil && moveAside(target, incoming) != nil {
		_ = os.RemoveAll(target)
	}
	_ = os.Rename(going, target)
}

// restoreApp puts the old app back in target's place, the new one going to
// aside, whatever the swap back meets.
func restoreApp(target, old, aside string) error {
	if _, err := os.Stat(old); err != nil {
		return err
	}
	err := swapInto(target, old, aside)
	if err == nil {
		return nil
	}
	// The last step failed: the old app is in place, the new one beside it,
	// which the next start clears.
	if _, oldThere := os.Stat(old); oldThere != nil {
		if _, newBeside := os.Stat(target + updateSiblingOld); newBeside == nil {
			return nil
		}
	}
	// Otherwise the new app is still in place: it goes, the old one comes.
	if _, there := os.Stat(target); there == nil && moveAside(target, aside) != nil && os.RemoveAll(target) != nil {
		return err
	}
	return moveAside(old, target)
}

// moveAside moves a file or folder, copying when the two places are on
// different disks: once the copy is whole the move is done, and the original
// goes as far as it can.
func moveAside(from, to string) error {
	if err := os.Rename(from, to); err == nil {
		return nil
	}
	if _, err := os.Lstat(from); err != nil {
		return err
	}
	if err := copyTree(from, to); err != nil {
		_ = os.RemoveAll(to)
		return err
	}
	_ = os.RemoveAll(from)
	return nil
}

// copyTree copies a file or folder with its links; what is neither (a
// socket, a pipe) stays behind.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			return os.MkdirAll(target, info.Mode().Perm()|0o700)
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case !info.Mode().IsRegular():
			return nil
		}
		return copyFile(path, target, info.Mode().Perm())
	})
}

// startInstalled starts the installed app's program — behind its window
// when the app it replaces had been opened at login — answering it and a
// channel closed once it has ended.
func startInstalled(target string, background bool) (*exec.Cmd, <-chan struct{}, error) {
	entries, err := os.ReadDir(filepath.Join(target, "Contents", "MacOS"))
	if err != nil || len(entries) == 0 {
		return nil, nil, errors.New("the app holds no program")
	}
	// Its output goes nowhere rather than into a pipe that would close with
	// the helper.
	command := exec.Command(filepath.Join(target, "Contents", "MacOS", entries[0].Name()))
	if background {
		command.Args = append(command.Args, "--background")
	}
	command.Env = os.Environ()
	detach(command)
	if err := command.Start(); err != nil {
		return nil, nil, err
	}
	ended := make(chan struct{})
	go func() {
		_ = command.Wait()
		close(ended)
	}()
	return command, ended, nil
}
