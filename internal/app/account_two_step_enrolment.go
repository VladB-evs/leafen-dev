package app

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// An organization that asks its members to sign in with a password and
// 2-step verification (the organization module's PasswordTwoStep) has a
// member without 2-step verification — one who never turned it on, an
// account an administrator made, or one whose administrator turned it off
// for a lost authenticator — turn it on right after signing in with a
// password, or with the account's first link (account_link_sign_in.go),
// before the workspace opens: the account's state says so
// (twoStepRequired, /account/state) and the app's sign-in steps ask for it.
// Turning it on with this sign-in's code counts this sign-in as gone through
// it. A sign-in by passkey or by a provider isn't asked, its own second step
// standing in; owners and guests aren't, as the policy leaves them.

// accountTwoStepEnrolmentAsked says whether the account, signed in with a
// password or its first link in this browser session, is to turn on 2-step
// verification before going on.
func accountTwoStepEnrolmentAsked(app core.App, userID, sessionID string) (bool, error) {
	asked := organizationPolicy.PasswordTwoStep
	if asked == nil || sessionID == "" {
		return false, nil
	}
	method, err := browserSessionSignInMethod(app, sessionID, userID)
	if err != nil || (method != samlAuthenticationMethodPassword && method != authSessionMethodAccountLink) {
		return false, err
	}
	if on, err := accountHasTwoStepVerification(app, userID); err != nil || on {
		return false, err
	}
	return asked(app, userID)
}
