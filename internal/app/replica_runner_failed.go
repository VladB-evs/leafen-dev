package app

import "time"

// failed notes a start or a tick that didn't go: the screen shows it, and
// past a minute behind, administrators hear. It reports whether it noted one.
//
// A step the server's own store kept waiting — busy: another program, a
// backup or a long write holding a write lock, the log database's included,
// where the files' list is kept (replica_files.go) — is no failure of the
// replica, by the busy store's rule (runner_turn_wait.go): it is said as a
// wait and comes again, and counts toward neither the minute behind, the
// failing state nor administrators' notice; what counts there is what the
// replica's place answers and how far behind the replica is.
func (runner *replicationRunner) failed(err error) bool {
	if runnerTurnWaited(runner.app, "replica.run", err, diagnosticSourcePosition(1)) {
		return false
	}
	code := replicationErrorCode(err)
	now := time.Now()
	alert := false
	runner.setStatus(func(status *replicationStatus) {
		status.ErrorCode = code
		if status.BehindSince.IsZero() {
			status.BehindSince = now
		}
		if now.Sub(status.BehindSince) >= replicaFailingAfter || code == errorCodeReplicaOwnedElsewhere {
			if status.State != replicationStateFailing {
				status.FailingSince, alert = now, true
			}
			status.State = replicationStateFailing
		}
	})
	runner.app.Logger().Warn("replica: couldn't send changes", "error", err)
	if alert {
		if err := alertReplicationFailing(runner.app, code, now); err != nil {
			runner.app.Logger().Warn("replica: couldn't tell administrators", "error", err)
		}
	}
	return true
}
