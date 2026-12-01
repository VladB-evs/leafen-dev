package organization

import "errors"

// withoutRunnerLabel is what stopped a runner's turn without the runner's own
// label — the sentinel it joins to every failure it reports, as
// ErrAuditRetentionUnavailable — so the busy store's one rule
// (leafen.LogRunnerTurnWait) reads the cause itself: a turn that found the
// store only busy waited, and said so as a warning, not as the runner failing.
func withoutRunnerLabel(err, label error) error {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return err
	}
	rest := []error{}
	for _, child := range joined.Unwrap() {
		if child != nil && child != label {
			rest = append(rest, child)
		}
	}
	return errors.Join(rest...)
}
