package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// An organization settings change that leaves every setting as it was — a
// member given the role they have, deactivated again or reactivated while
// active, a group or the organization given the name it has, a group given a
// member it holds or losing one it doesn't, an admin role given twice, a
// period or a policy set to what it is — is made as nothing: its answer is
// the settings as they are and its request id is kept for a resend, but the
// settings keep their revision, the audit log keeps no line (a saved role
// once read "Member → Member") and a key's call asks its person nothing for
// it. What decides it is the change itself, by the one rule its actions keep:
// each writes a row only where its value differs, so a change that wrote no
// row changed nothing.

// organizationSettingsUnchanged says whether the change's actions wrote no
// row in its transaction since rowsBefore (databaseRowsChanged).
func organizationSettingsUnchanged(txApp core.App, rowsBefore int64) (bool, error) {
	rowsAfter, err := databaseRowsChanged(txApp)
	return rowsAfter == rowsBefore, err
}

// databaseRowsChanged is how many rows the connection — in a transaction,
// the transaction's — has inserted, updated or deleted so far, triggers'
// rows included; an UPDATE that sets a value it already has counts too, so
// an action writes only where its value differs.
func databaseRowsChanged(app core.App) (int64, error) {
	var changed int64
	err := app.DB().NewQuery(`SELECT total_changes()`).Row(&changed)
	return changed, err
}
