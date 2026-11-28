package app

import (
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// mcpOAuthRequestRefused answers a connection request validatedMCPOAuthRequest
// didn't take: expired or invalid, or — the database failing to read it —
// the server's failure, never told as a request that expired.
func mcpOAuthRequestRefused(event *core.RequestEvent, err error) error {
	if storageFailure(err) {
		return apiErrorFrom(event, http.StatusInternalServerError, errorCodeMCPOAuthFailed, "Couldn't read the MCP connection request.", err)
	}
	return apiError(event, http.StatusBadRequest, errorCodeMCPOAuthRequestInvalid, "The MCP connection request has expired or is invalid.")
}
