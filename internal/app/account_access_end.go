package app

import (
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// An account blocked by someone else — its password reset by an
// administrator or the server's command, turned off, suspended or
// deprovisioned by its organization, or put up for deletion — loses every
// way in at once, here: its logins on every browser and app, every AI
// connection it holds (MCP tokens, agent connections, apps connected over
// OAuth) with what each made, its personal access tokens, and what was
// still on its way to becoming one of these — device codes not used yet,
// connection codes, OAuth codes, and an agent's request to connect or a
// browser's to be signed in that it allowed but nobody picked up yet. An
// account turned on again, or its suspension lifted, starts with none of
// them: its person signs in and connects again, as nothing kept from before
// could know who holds it now. An address proven by its owner ends them too
// (account_email_proof.go). The account's own password change or reset by
// mail, and signing out everywhere, end its logins alone (account_password.go,
// auth_email.go).
//
// Things the account made for a workspace rather than itself — an internal
// connection's token, an app's short delegation — stop while the account
// can't act (accountMayAct) and aren't ended here.

// endAccountAccess ends everything that lets the account in, and answers how
// many logins ended.
func endAccountAccess(app core.App, userID string) (int64, error) {
	ended, err := revokeAllBrowserSessionsCount(app, userID)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC().UnixMilli()
	params := dbx.Params{"userId": userID, "now": now}
	for _, statement := range []string{
		`UPDATE {{leafen_notion_personal_access_tokens}} SET [[status]] = 'revoked', [[revoked_at]] = {:now}, [[updated_at]] = {:now}
			WHERE [[creator_id]] = {:userId} AND [[status]] = 'active'`,
		`DELETE FROM {{leafen_account_device_codes}} WHERE [[owner_id]] = {:userId} AND [[used_at]] = 0`,
		`DELETE FROM {{leafen_mcp_connection_codes}} WHERE [[owner_id]] = {:userId} AND [[used_at]] = 0`,
		`DELETE FROM {{leafen_mcp_oauth_authorizations}} WHERE [[owner_id]] = {:userId}`,
		`UPDATE {{leafen_mcp_device_connections}} SET [[status]] = 'declined', [[decided_at]] = {:now}
			WHERE [[owner_id]] = {:userId} AND [[status]] = 'approved'`,
		`UPDATE {{leafen_agent_sign_in_requests}} SET [[status]] = 'declined', [[decided_at]] = {:now}
			WHERE [[owner_id]] = {:userId} AND [[status]] = 'approved'`,
	} {
		if _, err := app.DB().NewQuery(statement).Bind(params).Execute(); err != nil {
			return 0, err
		}
	}
	return ended, endAccountConnections(app, userID, now)
}

// endAccountConnections ends every AI connection the account holds, and
// what each made.
func endAccountConnections(app core.App, userID string, now int64) error {
	connections := []string{}
	if err := app.DB().NewQuery(`SELECT [[id]] FROM {{leafen_mcp_connections}}
		WHERE [[owner_id]] = {:userId} AND [[revoked_at]] = 0`).
		Bind(dbx.Params{"userId": userID}).Column(&connections); err != nil {
		return err
	}
	if len(connections) == 0 {
		return nil
	}
	if _, err := app.DB().NewQuery(`
		UPDATE {{leafen_mcp_connections}} SET [[revoked_at]] = {:now}, [[retire_after]] = {:retireAfter}
		WHERE [[owner_id]] = {:userId} AND [[revoked_at]] = 0
	`).Bind(dbx.Params{
		"userId": userID, "now": now, "retireAfter": now + int64(mcpCredentialRetentionMilliseconds),
	}).Execute(); err != nil {
		return err
	}
	if err := revokeConnectionChildren(app, connections, now); err != nil {
		return err
	}
	notifyMCPCredentialRegistryAfterCommit(app)
	return nil
}
