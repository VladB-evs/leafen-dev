package app

import (
	"context"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// What a mail server answered is written to the email's row as it answers,
// and that write holds on while the store is busy or unavailable — another
// program, a backup or a long write holding the write lock — trying again as
// the busy store's rule has a turn do (runnerTurnBusyDelay). Given up at
// once, the row still read as unsent and the email went again: with another
// program taking the write lock as the server answered, each person got the
// same email twice (NAS-class server). What a runner sends from its rows
// all keeps it: activity emails, digests, invitations, workspace adds,
// managed users' notices, web pushes, Slack messages and webhooks.

// emailSettleHold is how long the write of a mail server's answer holds on,
// the time an activity email's claim keeps it.
const emailSettleHold = notificationEmailLease - runnerTurnBusyDelay

// holdSettleAfterSend makes settle, the write of a mail server's answer, and
// makes it again while the store is busy or unavailable, till `until`.
func holdSettleAfterSend(ctx context.Context, app core.App, operation string, until time.Time, settle func() error) error {
	for {
		err := settle()
		if err == nil || !storePassing(err) || ctx.Err() != nil || !time.Now().Add(runnerTurnBusyDelay).Before(until) {
			return err
		}
		logRunnerTurnWait(app, operation, err)
		timer := time.NewTimer(runnerTurnBusyDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// settleNotificationEmailsAfterSend settles activity emails a mail server
// has taken, or may have, while their claim keeps them.
func settleNotificationEmailsAfterSend(
	ctx context.Context, app core.App, lease string, rows []storedNotificationEmail, status, code string, now time.Time,
) error {
	return holdSettleAfterSend(ctx, app, "notification.email.send", now.Add(emailSettleHold), func() error {
		return settleNotificationEmails(ctx, app, lease, rows, status, code, now)
	})
}
