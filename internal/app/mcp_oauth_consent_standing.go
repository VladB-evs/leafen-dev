package app

import (
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// What the consent screen says of its person before they choose
// (readMCPOAuthConsent): how many connections they may still make — an app
// acting as itself counts under its own account, so none for it — and, for
// an agent's program, why no agent connection of theirs can be made where it
// would reach none of their workspaces (agentConnectNothingToReach): they are
// only a guest here, in organizations that turned guests' agents off, or have
// no workspace yet. The screen says that in place of an "연결 허용" lying
// pressed down with no reason.
const (
	mcpConsentAgentRefusalGuest       = "guest"
	mcpConsentAgentRefusalNoWorkspace = "noWorkspace"
)

func mcpConsentStanding(app core.App, personID, clientID, resource string, integration bool, response *mcpOAuthConsentResponse) error {
	if integration {
		return nil
	}
	var err error
	if response.ActiveConnections, err = countActiveMCPConnections(app, personID, time.Now().UnixMilli()); err != nil {
		return err
	}
	response.ConnectionLimit = maxActiveMCPConnectionsPerOwner
	if !oauthAgentConnection(clientID, resource) {
		return nil
	}
	if reached, err := userKeyPersonWorkspaces(app, personID); err != nil || len(reached) > 0 {
		return err
	}
	switch refusal := agentConnectNothingToReach(app, personID); {
	case errors.Is(refusal, errAgentConnectGuest):
		response.AgentRefusal = mcpConsentAgentRefusalGuest
	case errors.Is(refusal, errAgentConnectNoWorkspace):
		response.AgentRefusal = mcpConsentAgentRefusalNoWorkspace
	default:
		return refusal
	}
	return nil
}
