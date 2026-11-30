package app

import (
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// A WebDAV server may lock the path a write names for as long as the
// write runs, and answer another write to that path meanwhile 423 Locked:
// golang.org/x/net/webdav does so for MKCOL, PUT, DELETE and both ends of a
// MOVE, which rclone's and Caddy's WebDAV are built on. One store is used
// from several goroutines at once (a replica's database, files and beat),
// so two of them making the same new folder made one fail (2026-11-29). A
// store makes a folder once at a time, the others waiting for its answer,
// and a write answered 423 is asked again after a short wait, as the write
// holding the path is another request — of this server's or another
// device's — that ends: a folder made meanwhile is then found there, a file
// written or a folder moved or removed meanwhile answers as it now stands.
// A path still locked after the waits, as by a client holding a LOCK of its
// own, fails as before.

// webdavBackupLockedWaits are the waits before a write answered 423 Locked
// is asked again: about six seconds in all, each drawn from half to one and
// a half of it (askAgain), so writers turned away together don't come back
// together.
var webdavBackupLockedWaits = []time.Duration{
	25 * time.Millisecond, 50 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond,
	400 * time.Millisecond, 800 * time.Millisecond, 1600 * time.Millisecond, 3200 * time.Millisecond,
}

// webdavBackupLocked is a write the server answered 423 Locked, in the
// words of any other answer the store can't go on from.
type webdavBackupLocked struct{ error }

func (locked webdavBackupLocked) Unwrap() error { return locked.error }

// whileLocked runs a write, and again after each wait while the server
// answers it 423 Locked; a write is whole each time, its checks of what is
// there asked again.
func (store *webdavBackupStore) whileLocked(write func() error) error {
	return store.askAgain(webdavBackupLockedWaits, func(err error) bool {
		var locked webdavBackupLocked
		return errors.As(err, &locked)
	}, write)
}

// A listing (PROPFIND) of a path that goes meanwhile — moved or removed by
// another request — may fail: golang.org/x/net/webdav reads a path's
// properties after finding it there, and when it is gone by then answers
// 500, or 200 with nothing in it (2026-11-29). It is asked again after a
// short wait, then answering as the path now stands (most often not
// there); a server that answers so for good fails as before, a moment
// later.

// webdavBackupRacedWaits are the waits before a listing answered so is
// asked again: under half a second in all.
var webdavBackupRacedWaits = []time.Duration{25 * time.Millisecond, 50 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond}

// webdavBackupRaced is a listing the server answered so, in the words of
// any other answer the store can't go on from.
type webdavBackupRaced struct{ error }

func (raced webdavBackupRaced) Unwrap() error { return raced.error }

// askAgain runs a request, and again after each wait while its answer is
// one to ask again; each wait is drawn from half to one and a half of it.
func (store *webdavBackupStore) askAgain(waits []time.Duration, again func(error) bool, run func() error) error {
	err := run()
	for _, wait := range waits {
		if !again(err) {
			return err
		}
		timer := time.NewTimer(wait/2 + rand.N(wait))
		select {
		case <-store.ctx.Done():
			timer.Stop()
			return err
		case <-timer.C:
		}
		err = run()
	}
	return err
}

// foldersMaking holds the folders a store is making now: one is made by
// the first to ask, and the others asking meanwhile wait for its answer.
type foldersMaking struct {
	mu     sync.Mutex
	making map[string]*folderMaking
}

type folderMaking struct {
	done chan struct{}
	err  error
}

// once makes the folder, or waits for the one making it now and answers as
// it did.
func (folders *foldersMaking) once(path string, makeFolder func() error) error {
	folders.mu.Lock()
	if current, ok := folders.making[path]; ok {
		folders.mu.Unlock()
		<-current.done
		return current.err
	}
	if folders.making == nil {
		folders.making = map[string]*folderMaking{}
	}
	current := &folderMaking{done: make(chan struct{})}
	folders.making[path] = current
	folders.mu.Unlock()
	defer func() {
		folders.mu.Lock()
		delete(folders.making, path)
		folders.mu.Unlock()
		close(current.done)
	}()
	current.err = makeFolder()
	return current.err
}
