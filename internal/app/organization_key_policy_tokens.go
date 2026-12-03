package app

import (
	"database/sql"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// An organization's key policy (user_key_policy.go) — keys allowed or not,
// and how soon a key must end — reaches every key its workspaces take: an
// agent's key, an MCP token, and the workspace's Notion-compatible tokens,
// an API token connection's (notion_internal_connections.go) and a
// personal access token (personal_access_tokens.go). The policy reads "every
// key of this organization's workspaces", so an administrator who holds keys
// to 30 days finds no token there living a year, or for ever. One rule
// decides each: organizationKeyDenialOf as a token is used, notionTokenHeldExpiry
// as one is made or made again — made within the policy's days rather than
// refused, so making one is as before. Without a policy an API token
// connection's token doesn't end, as Notion's doesn't.

const dayMillis = int64(24 * time.Hour / time.Millisecond)

// organizationKeyDenialOf says why the organizations of these workspaces
// refuse a key made at created that ends at expiresAt (0: never), or nothing.
func organizationKeyDenialOf(app core.App, workspaceIDs []string, created, expiresAt int64) (string, error) {
	for _, workspaceID := range workspaceIDs {
		organizationID, err := workspaceOrganizationOf(app, workspaceID)
		if err != nil {
			return "", err
		}
		if organizationID == "" {
			continue
		}
		policy, err := loadOrganizationUserKeyPolicy(app, organizationID)
		if err != nil {
			return "", err
		}
		if denial := organizationUserKeyDenial(policy, created, expiresAt); denial != "" {
			return denial, nil
		}
	}
	return "", nil
}

// workspaceOrganizationOf is the organization a workspace is in, or "".
func workspaceOrganizationOf(app core.App, workspaceID string) (string, error) {
	var organizationID string
	err := app.DB().NewQuery(`SELECT [[organization]] FROM {{leafen_workspaces}} WHERE [[id]] = {:id}`).
		Bind(dbx.Params{"id": workspaceID}).Row(&organizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return organizationID, err
}

// notionTokenHeldExpiry is when a Notion-compatible token of the workspace
// made at created ends: expiresAt (0: never) or, where its organization
// holds keys to fewer days, sooner — or a refusal where it allows no keys.
func notionTokenHeldExpiry(app core.App, workspaceID string, created, expiresAt int64) (int64, error) {
	organizationID, err := workspaceOrganizationOf(app, workspaceID)
	if err != nil || organizationID == "" {
		return expiresAt, err
	}
	policy, err := loadOrganizationUserKeyPolicy(app, organizationID)
	if err != nil {
		return 0, err
	}
	if !policy.KeysAllowed {
		return 0, userKeyPolicyError{organizationKeysOffDenial}
	}
	if held := created + int64(policy.MaxDays)*dayMillis; policy.MaxDays > 0 && (expiresAt == 0 || held < expiresAt) {
		return held, nil
	}
	return expiresAt, nil
}

// notionTokenRefusalRequestKey keeps why a request's Notion-compatible token
// was refused by its organization's policy, for the answer to say
// (notionUnauthorized): its person makes it again, within the policy.
const notionTokenRefusalRequestKey = "leafenNotionTokenRefusal"

// notionTokenPolicyRefuses says whether the workspace's organization
// refuses a token made at created that ends at expiresAt, keeping why.
func notionTokenPolicyRefuses(event *core.RequestEvent, workspaceID string, created, expiresAt int64) (bool, error) {
	denial, err := organizationKeyDenialOf(event.App, []string{workspaceID}, created, expiresAt)
	if err != nil {
		return true, err
	}
	if denial != "" {
		event.Set(notionTokenRefusalRequestKey, denial)
	}
	return denial != "", nil
}

// notionTokenRefusalOf is why the request's token was refused by policy, or "".
func notionTokenRefusalOf(event *core.RequestEvent) string {
	denial, _ := event.Get(notionTokenRefusalRequestKey).(string)
	return denial
}
