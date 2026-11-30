package app

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A person's agent connects to what they reach: their workspaces and, as a
// guest, the pages shared with them (agent_guest_reach.go). One that would
// reach nothing can't be made, and every way to connect one says why in the
// same words, where before the consent screen's "연결 허용" lay pressed down
// with no reason: the OAuth consent screen (mcpConsentStanding), a
// connection code, a code typed in settings, `leafen connect`, a code
// another agent allows, and the answer an agent's request to connect gets
// (mcpDeviceAskAnswer).

// agentConnectNothingToReach is why a person whose agent would reach none of
// their workspaces can't connect one: they are only a guest here, in
// organizations that have turned guests' agents off, or have no workspace
// yet.
func agentConnectNothingToReach(app core.App, personID string) error {
	guest, err := loadBootstrapGuestWorkspaceWindow(app, personID, "", "", 1)
	if err != nil {
		return err
	}
	if len(guest) > 0 {
		return errAgentConnectGuest
	}
	return errAgentConnectNoWorkspace
}

// agentConnectRefusalWords are the words an API answer gives a refusal of
// agentConnectNothingToReach, to the person or their agent; false for any
// other error.
func agentConnectRefusalWords(err error) (string, bool) {
	switch {
	case errors.Is(err, errAgentConnectGuest):
		return "You're a guest here, and the organization that shared pages with you has turned guests' agents off, so an agent of yours can't connect. " +
			"An administrator there may turn them back on.", true
	case errors.Is(err, errAgentConnectNoWorkspace):
		return "You have no workspace for an agent to reach yet.", true
	}
	return "", false
}
