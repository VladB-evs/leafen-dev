package app

// The busy store's one rule (runner_turn_wait.go, jobs_settle.go) for the
// organization module: LogRunnerTurnWait says a turn that found the store
// only busy waited, as a warning, and reports whether it did; StorePassing
// says whether a job's turn was stopped by the store being busy or
// unavailable, which the job runner has the job try again from where it was,
// never counting it — a job's own handler leaves such a turn to it.
// HoldSettleAfterSend makes the write of what a mail server answered, again
// while the store is busy, till EmailSettleHold has passed
// (notification_email_after_send.go).
var (
	LogRunnerTurnWait   = logRunnerTurnWait
	StorePassing        = storePassing
	HoldSettleAfterSend = holdSettleAfterSend
)

// EmailSettleHold is how long that write holds on after a turn began.
const EmailSettleHold = emailSettleHold

// storePassing is whether err is, or carries, the store busy or unavailable
// (sqliteOperationalErrorClass).
func storePassing(err error) bool {
	return sqliteOperationalErrorClass(err) != sqliteOperationalNone
}
