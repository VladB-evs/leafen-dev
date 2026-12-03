package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Migration 899 lets one person own several organizations. The owner's index
// on leafen_organizations was unique — an organization a person at most — so
// passing an organization to someone who had made a workspace of their own,
// and with it an organization of their own, failed as the server's error,
// and so did most passings: whoever makes a workspace owns an organization.
// The index stays, for finding a person's organizations, without being
// unique; a new workspace of theirs goes to the first organization they made
// (ensureOwnerOrganization).

const (
	organizationOwnerIndex       = "idx_leafen_organizations_owner"
	organizationOwnerUniqueIndex = "CREATE UNIQUE INDEX `" + organizationOwnerIndex + "`"
	organizationOwnerPlainIndex  = "CREATE INDEX `" + organizationOwnerIndex + "`"
)

func ensureNativeOrganizationOwnersOfSeveral(app core.App) error {
	for _, statement := range []string{
		"DROP INDEX IF EXISTS `" + organizationOwnerIndex + "`",
		organizationOwnerPlainIndex + " ON `leafen_organizations` (`owner`)",
	} {
		if _, err := app.DB().NewQuery(statement).Execute(); err != nil {
			return err
		}
	}
	// PocketBase keeps a collection's indexes beside it and makes them again
	// from there whenever the collection is saved.
	if _, err := app.DB().NewQuery(`UPDATE {{_collections}} SET [[indexes]] = replace([[indexes]], {:unique}, {:plain})
		WHERE [[name]] = {:collection}`).Bind(dbx.Params{
		"unique": organizationOwnerUniqueIndex, "plain": organizationOwnerPlainIndex, "collection": organizationsCollection,
	}).Execute(); err != nil {
		return err
	}
	return validateNativeOrganizationOwnersOfSeveral(app)
}

func validateNativeOrganizationOwnersOfSeveral(app core.App) error {
	var plain, unique int
	if err := app.DB().NewQuery(`SELECT
		(SELECT COUNT(*) FROM pragma_index_list('leafen_organizations') WHERE [[name]] = {:index} AND [[unique]] = 0),
		(SELECT COUNT(*) FROM {{_collections}} WHERE [[name]] = {:collection} AND instr([[indexes]], {:unique}) > 0)`).
		Bind(dbx.Params{"index": organizationOwnerIndex, "collection": organizationsCollection, "unique": organizationOwnerUniqueIndex}).
		Row(&plain, &unique); err != nil {
		return err
	}
	if plain != 1 || unique != 0 {
		return errors.New(errorCodeSchemaMigrationHistoryInvalid)
	}
	return nil
}
