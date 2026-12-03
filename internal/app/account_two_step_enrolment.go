package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// An organization that asks its members to log in with a password and 2-step
// verification (the organization module's PasswordTwoStep) holds a member's
// sign-in that hasn't gone through both — a device joined with a code, a
// password's sign-in without 2-step verification, the account's first link
// (account_link_sign_in.go) — to its first steps, before the workspace opens:
// choosing a password where the account has none its person knows, turning
// on 2-step verification, or, where it is on, confirming this sign-in with
// the authenticator's code. The account's state says which
// (/account/state), the app's sign-in steps ask for them, and nothing else
// answers that sign-in meanwhile (refuseHeldSignInCall); done, it reaches
// everything as before. Turning the rule on so signs no one out: a member
// who joined by a code or an invitation and never had a password goes on
// from the device in hand, where signing them out left them no way back but
// an administrator's reset. Turning 2-step verification on with this
// sign-in's code counts this sign-in as gone through it. A sign-in by
// passkey or by a provider isn't held, its own second step standing in;
// owners and guests aren't, as the rule leaves them.

// signInRuleSteps is what a sign-in still owes its organization's login rule.
type signInRuleSteps struct {
	// Password: the account has no password its person knows.
	Password bool
	// TwoStep: 2-step verification is off.
	TwoStep bool
	// Code: it is on, and this sign-in hasn't shown a code.
	Code bool
}

func (steps signInRuleSteps) held() bool { return steps.Password || steps.TwoStep || steps.Code }

// signInRuleMethod says whether a sign-in made this way answers to the rule.
func signInRuleMethod(method string) bool {
	return method == authSessionMethodDevice || method == samlAuthenticationMethodPassword ||
		method == authSessionMethodAccountLink
}

// organizationSignInRuleSteps is what the sign-in — made by `method`, its
// session `sessionID` — still owes the login rule of an organization the
// account is an active member of; none where no organization asks.
func organizationSignInRuleSteps(app core.App, method, sessionID, userID string) (signInRuleSteps, error) {
	asked := organizationPolicy.PasswordTwoStep
	if asked == nil || sessionID == "" || !signInRuleMethod(method) {
		return signInRuleSteps{}, nil
	}
	if on, err := asked(app, userID); err != nil || !on {
		return signInRuleSteps{}, err
	}
	known, err := accountPasswordKnown(app, userID)
	if err != nil {
		return signInRuleSteps{}, err
	}
	twoStep, err := accountHasTwoStepVerification(app, userID)
	if err != nil {
		return signInRuleSteps{}, err
	}
	steps := signInRuleSteps{Password: !known, TwoStep: !twoStep}
	if twoStep {
		factor, err := browserSessionSecondFactor(app, sessionID, userID)
		if err != nil {
			return signInRuleSteps{}, err
		}
		steps.Code = factor == ""
	}
	return steps, nil
}

// currentSignInRuleSteps is what the asking browser sign-in still owes its
// organization's login rule.
func currentSignInRuleSteps(event *core.RequestEvent, userID string) (signInRuleSteps, error) {
	sessionID := currentBrowserSessionID(event)
	method, err := browserSessionSignInMethod(event.App, sessionID, userID)
	if err != nil {
		return signInRuleSteps{}, err
	}
	return organizationSignInRuleSteps(event.App, method, sessionID, userID)
}
