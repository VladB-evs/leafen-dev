package app

import (
	"context"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// nextNotificationEmailLeaseLapse is when the first claim of activity emails
// ends, -1 for none: a turn the store stopped while emails were claimed —
// another program holding the write lock — leaves them claimed, and the
// runner comes back as the claim lapses to send them, where with nothing else
// due it waited its hour (2026-12-01, NAS-class server: an email claimed at
// a busy turn was still unsent eleven minutes on).
func nextNotificationEmailLeaseLapse(ctx context.Context, app core.App) (int64, error) {
	var lapse int64 = -1
	err := app.DB().NewQuery(`
		SELECT COALESCE(MIN([[lease_until]]), -1) FROM {{leafen_notification_emails}}
		INDEXED BY [[idx_leafen_notification_emails_claimed]]
		WHERE [[status]] = 'claimed'
	`).WithContext(ctx).Row(&lapse)
	return lapse, err
}
