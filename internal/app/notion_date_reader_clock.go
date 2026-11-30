package app

import (
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// notionReaderClock is the clock the Public API reads a date's time kept on
// no clock of its own on — one the screen saved as a wall-clock time alone
// before it wrote the writer's offset, or a CSV kept so: its reader's, as the
// screen reads such a time on its viewer's and the agents on their person's
// (person_clock.go). Read as UTC's, the same time was nine hours apart on the
// API from the screen and the agents in Seoul (2026-11-29). The reader's
// zone is loaded only when such a time is read.
func notionReaderClock(app core.App, principalID string) func() *time.Location {
	var clock *time.Location
	return func() *time.Location {
		if clock == nil {
			clock = personLocation(app, principalID)
		}
		return clock
	}
}
