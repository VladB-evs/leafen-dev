package app

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The read boundary. A read either found its rows, found none, or failed —
// and a failed read is not "none": a read whose error was dropped left its
// result empty when the database was busy for a moment, and the caller
// decided on what it never saw — no such page, no permission, nothing to
// delete, not set up yet (2026-11-28: an outside review of the 0.2.0 sources
// counted over a hundred such reads). Reads go through these helpers, which
// tell a missing row (found false, no error) from a failed read (an error
// the caller sends up), or keep their own error and decide on it; the build
// refuses a read whose error is dropped without a comment saying why that is
// safe (scripts/check-dropped-reads).
//
// A read the database refused as busy at once — before SQLite's own wait
// for the lock (sqliteBusyTimeout) — is tried again for a moment, out of the
// person's sight; one that waited that out, or is still busy after
// readBusyRetryFor, fails as busy, and each caller answers it as it answers
// any busy database (busyAnswer: 503 with Retry-After, which the app sends
// again by itself).

const (
	// readBusyRetryFor is how long after its first try a read the database
	// refused as busy is tried again.
	readBusyRetryFor = time.Second
	// readBusyFirstWait is the wait before the first try again; each wait
	// after it is twice the one before.
	readBusyFirstWait = 20 * time.Millisecond
)

// retryBusyRead runs read, and again while the database refuses it as busy,
// until readBusyRetryFor after the first try or until ctx ends.
func retryBusyRead(ctx context.Context, read func() error) error {
	start, wait := time.Now(), readBusyFirstWait
	for {
		err := read()
		if err == nil || !isSQLiteBusyError(err) || time.Since(start)+wait > readBusyRetryFor {
			return err
		}
		if ctx == nil {
			time.Sleep(wait)
		} else {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return err
			case <-timer.C:
			}
		}
		wait *= 2
	}
}

// rowFound is a one-row read's error as whether its row was there: no row
// is not found, not a failure.
func rowFound(err error) (bool, error) {
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, sql.ErrNoRows):
		return false, nil
	}
	return false, err
}

// queryRow reads the first row's columns into into: found is false when
// there is no row, err a read that failed.
func queryRow(query *dbx.Query, into ...any) (bool, error) {
	return rowFound(retryBusyRead(query.Context(), func() error { return query.Row(into...) }))
}

// queryOne reads the first row into the struct or map into, as queryRow.
func queryOne(query *dbx.Query, into any) (bool, error) {
	return rowFound(retryBusyRead(query.Context(), func() error { return query.One(into) }))
}

// queryAll reads every row into the slice into; none leaves it empty.
func queryAll(query *dbx.Query, into any) error {
	return retryBusyRead(query.Context(), func() error { return query.All(into) })
}

// queryColumn reads every row's first column into the slice into.
func queryColumn(query *dbx.Query, into any) error {
	return retryBusyRead(query.Context(), func() error { return query.Column(into) })
}

// findRecordByID is the record of collection with id: found is false when
// there is none, err a read that failed.
func findRecordByID(app core.App, collection any, id string) (*core.Record, bool, error) {
	var record *core.Record
	found, err := rowFound(retryBusyRead(context.Background(), func() error {
		var err error
		record, err = app.FindRecordById(collection, id)
		return err
	}))
	if !found {
		return nil, found, err
	}
	return record, true, nil
}

// dataSchemaVersion is the newest schema step the data holds; err is that
// not read — never a data folder of no steps.
func dataSchemaVersion(app core.App) (int, error) {
	version := 0
	_, err := queryRow(app.DB().NewQuery(`SELECT COALESCE(MAX([[version]]), 0) FROM {{leafen_schema_migrations}}`), &version)
	return version, err
}
