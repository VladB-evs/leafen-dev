package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// checkDestination is the problem of where a plan puts the import: a page it
// may not go under (notionMigrationDestinationProblem), or none named by a
// person who may make no private page, where an import with none goes
// (privateTopClosed).
func (c *notionMigrationPlanChecker) checkDestination(app core.App, stored storedNotionMigration, destination string) error {
	if destination != "" {
		code, err := notionMigrationDestinationProblem(app, stored.Owner, stored.WorkspaceID, destination)
		if err == nil && code != "" {
			c.problem(code, destination, "", "")
		}
		return err
	}
	closed, err := privateTopClosed(app, stored.Owner, stored.WorkspaceID)
	// One no longer in the workspace runs nothing there whatever it says.
	if isPermissionDenied(err) {
		return nil
	}
	if closed {
		c.problem(notionMigrationProblemDestinationRequired, "", "", "")
	}
	return err
}
