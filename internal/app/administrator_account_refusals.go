package app

import (
	"errors"
	"fmt"
)

// An administrator's account refusals for a revision that moved say where it
// is read again, as the other revision refusals do (revisionMovedMessage):
// the account's in the accounts list, a cleanup's in the cleanup it follows,
// and the list's own, while its pages are read, from its first page. A
// change the account's or the cleanup's state can't take says that state
// instead, as reading its revision again wouldn't let it through. One code
// answers them all, as before.
var (
	errAdministratorDirectoryRevision = fmt.Errorf("%w: list", errAdministratorAccountRevision)
	errAdministratorCleanupRevision   = fmt.Errorf("%w: cleanup", errAdministratorAccountRevision)
)

// administratorAccountRevisionRefusal is why a change at the revision given
// can't be made to the account as it is, or nil.
func administratorAccountRevisionRefusal(state storedAdministratorAccountState, expected int) error {
	switch {
	case state.Status == administratorAccountStatusDeleting:
		return refuse(errAdministratorAccountRevision, "the account is being deleted; "+
			"GET /admin/accounts/{accountId}/cleanup/{jobId} follows it (cleanupJobId in GET /admin/accounts)")
	case state.Status == administratorAccountStatusDeleted:
		return refuse(errAdministratorAccountRevision, "the account is deleted")
	case state.Revision != expected:
		return errAdministratorAccountRevision
	}
	return nil
}

// administratorAccountRevisionMessage is the words of a refusal for a
// revision, or a state, that doesn't let the change through.
func administratorAccountRevisionMessage(err error) string {
	reason := refusalReason(err)
	switch {
	case errors.Is(err, errAdministratorDirectoryRevision):
		return pagesMovedMessage("The accounts changed since the list's first page was read",
			"GET /admin/accounts without cursor or authorityRevision", "nextCursor and authorityRevision")
	case errors.Is(err, errAdministratorCleanupRevision) && reason != "":
		return refusalMessage("The cleanup can't take this change now.", reason)
	case errors.Is(err, errAdministratorCleanupRevision):
		return revisionMovedMessage("The cleanup changed since it was read", revisionReadAdminCleanup)
	case reason != "":
		return refusalMessage("The account can't take this change now.", reason)
	}
	return revisionMovedMessage("The account changed since it was read", revisionReadAdminAccount)
}

// administratorCleanupStateRefusal is why a cleanup as it is can't take a
// change, or nil: one not waiting for its successors (for its assignments,
// not choosing them) says so.
func administratorCleanupStateRefusal(job storedJob, payload administratorAccountCleanupPayload, assigning bool) error {
	if job.Status != administratorAccountCleanupWaitingStatus || assigning && payload.Phase != administratorAccountCleanupPhaseAssignments {
		return refuse(errAdministratorCleanupRevision, "the cleanup isn't waiting for its successors; it is %s (phase %s)",
			administratorCleanupStatus(job), payload.Phase)
	}
	return nil
}
