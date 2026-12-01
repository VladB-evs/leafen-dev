package app

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A page deleted for good is gone at once: in its 30 days (page_deletion_hold.go)
// its fence keeps it out of every road, and each answers it as a page not
// found — a page's read, its content graph, its access, its room's storage and
// a change to it alike (2026-11-30: its content graph answered 423 "This page
// is being deleted permanently." and its access read busy "deleting" for the
// 30 days, where the page's own read said not found, and a page left open
// waited for a deletion that never ended). Only a deletion job under way —
// its pages being removed, after the 30 days, a purge at once, or a server
// administrator's deletion — holds a page as busy for the while it runs; a
// page in its 30 days, or under one, stays gone meanwhile.

// pagePermanentDeleteRunning says a deletion job is taking the page, or a
// page above it, away, and neither is in its 30 days (page_life.go).
func pagePermanentDeleteRunning(app core.App, pageID string) (bool, error) {
	life, err := readPageLife(app, pageID)
	return life.deletionRunning(), err
}
