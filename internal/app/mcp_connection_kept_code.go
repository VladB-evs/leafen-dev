package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A connection kept in place of a connection text's code: the text's
// commands, having found a connection of this Leafen's that already reaches
// what the code gives (agent_connect_reuse.go), send its code here with that
// connection's own key; the code must be its person's, unexpired, and give
// no workspace the connection doesn't reach. Nothing is traded: the code
// stays unused for any other agent the same text goes to. The life the
// person chose for the text's key holds the kept one: a key that would live
// longer than a key traded now ends when that one would, and the answer
// says so (2026-12-02: a shorter life chosen for a text left the agent's
// year-long key as it was).

const (
	mcpOwnCodePath      = "/mcp/connections/current/code"
	mcpOwnCodeBodyBytes = 1024
)

type mcpOwnCodeInput struct {
	Code string `json:"code"`
}

type mcpOwnCodeView struct {
	Status     string                 `json:"status"`
	Workspaces []mcpWorkspaceListItem `json:"workspaces"`
	// When the kept key ends, where the text's chosen life ended it sooner.
	ExpiresAt int64  `json:"expiresAt,omitzero"`
	Message   string `json:"message"`
}

var errMCPOwnCodeBeyond = errors.New("This connection doesn't reach every workspace the code gives: trade the code for a new " +
	"connection instead.")

func registerMCPOwnCodeRoute(event *core.ServeEvent) {
	event.Router.POST(apiRoot+mcpOwnCodePath, keepOwnMCPConnectionForCode).Bind(apis.BodyLimit(mcpOwnCodeBodyBytes))
}

// keepOwnMCPConnectionForCode keeps the request's connection in place of the
// connection the code would make.
func keepOwnMCPConnectionForCode(event *core.RequestEvent) error {
	key, answered, err := ownMCPConnectionKey(event)
	if answered {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(event.Request.Body, mcpOwnCodeBodyBytes+1))
	input := mcpOwnCodeInput{}
	if err != nil || len(body) > mcpOwnCodeBodyBytes || json.Unmarshal(body, &input) != nil {
		return apiError(event, http.StatusBadRequest, errorCodeMCPConnectionCodeInvalid, "This connection code is wrong, used or expired.")
	}
	if strings.TrimSpace(input.Code) == "" {
		return refuseMissingInput(event, errorCodeMCPConnectionCodeInvalid, "code", "the connection code your person's screen gave you.")
	}
	if !validMCPConnectionCode(strings.TrimSpace(input.Code)) {
		return apiError(event, http.StatusBadRequest, errorCodeMCPConnectionCodeInvalid, "This connection code is wrong, used or expired.")
	}
	shortened := int64(0)
	err = event.App.RunInTransaction(func(txApp core.App) error {
		now := time.Now().UnixMilli()
		stored := storedMCPConnectionCode{}
		err := txApp.DB().NewQuery(`SELECT [[id]], [[owner_id]], [[workspace_ids]], [[expires_in_days]]
			FROM {{leafen_mcp_connection_codes}} WHERE [[code_hash]] = {:codeHash} AND [[expires_at]] > {:now}`).
			Bind(dbx.Params{"codeHash": mcpTokenHash(strings.TrimSpace(input.Code)), "now": now}).One(&stored)
		// Another account's code reads as a wrong one: it names nothing of theirs.
		if errors.Is(err, sql.ErrNoRows) || err == nil && stored.OwnerID != key.OwnerID {
			return errMCPConnectionCodeInvalid
		}
		if err != nil {
			return err
		}
		given := []string{}
		if err := json.Unmarshal([]byte(stored.WorkspaceIDs), &given); err != nil {
			return err
		}
		reached, err := loadMCPConnectionWorkspaces(txApp, key.ConnectionID)
		if err != nil {
			return err
		}
		for _, workspaceID := range given {
			if !slices.Contains(reached, workspaceID) {
				return errMCPOwnCodeBeyond
			}
		}
		shortened, err = holdKeptKeyToCodeLife(txApp, key.ConnectionID, reached, stored.ExpiresInDays, now)
		return err
	})
	switch {
	case errors.Is(err, errMCPConnectionCodeInvalid):
		return apiError(event, http.StatusBadRequest, errorCodeMCPConnectionCodeInvalid, "This connection code is wrong, used or expired.")
	case errors.Is(err, errMCPOwnCodeBeyond):
		return apiError(event, http.StatusForbidden, errorCodeMCPScopeDenied, errMCPOwnCodeBeyond.Error())
	case err != nil:
		return mcpTokenSettingsFailure(event, err)
	}
	list, err := connectionWorkspaceList(event.App, key.ConnectionID)
	if err != nil {
		return mcpTokenSettingsFailure(event, err)
	}
	event.Response.Header().Set("Cache-Control", "no-store")
	view := mcpOwnCodeView{Status: "kept", Workspaces: list,
		Message: "Kept: the connection you hold takes this text's place, so nothing was traded and the code stays unused."}
	if shortened > 0 {
		view.ExpiresAt = shortened
		view.Message += " Its key now ends at " + time.UnixMilli(shortened).UTC().Format(time.RFC3339) +
			" (UTC), as the life your person chose for this text, which is sooner than before."
	}
	return event.JSON(http.StatusOK, view)
}

// holdKeptKeyToCodeLife ends the kept connection's key when a key traded
// now for the code would end, if that is sooner: the life the code keeps
// (0: the default), within its organizations' days. It gives the new end,
// or 0 when the key keeps its own.
func holdKeptKeyToCodeLife(txApp core.App, connectionID string, workspaceIDs []string, days int, now int64) (int64, error) {
	ends, err := mcpTokenExpiry(txApp, workspaceIDs, now, mcpTokenLifetimeOfDays(days))
	if err != nil {
		return 0, err
	}
	changed, err := txApp.DB().NewQuery(`UPDATE {{leafen_mcp_connections}} SET [[token_expires_at]] = {:ends}
		WHERE [[id]] = {:id} AND ([[token_expires_at]] = 0 OR [[token_expires_at]] > {:ends})`).
		Bind(dbx.Params{"id": connectionID, "ends": ends}).Execute()
	if err != nil {
		return 0, err
	}
	if rows, err := changed.RowsAffected(); err != nil || rows == 0 {
		return 0, err
	}
	return ends, nil
}
