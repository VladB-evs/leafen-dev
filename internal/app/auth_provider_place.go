package app

import (
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The place a browser sign-in through Google or OIDC started from — the
// page or ?workspace= link the sign-in screen showed — goes with its request
// to the server as "place" and comes back on the sign-in's return address
// (/auth/callback?…&place=…), refused or not, for the page to go on to
// (web/src/lib/reauthReturnPath.ts). The return comes to the server's public
// address, so a sign-in started at another of its addresses — localhost, a
// LAN address — would otherwise lose it with the tab storage of the address
// it left. A company's SAML sign-in keeps it in its stored relay state
// (organization/enterprise_saml.go).

const (
	authProviderPlaceParam    = "place"
	maxSignInReturnPlaceBytes = 1024
)

// signInReturnPlace is value when it names a place among this server's
// pages: a path of its own, not a sign-in step's or the API's; "" otherwise.
func signInReturnPlace(value string) string {
	if value == "" || len(value) > maxSignInReturnPlaceBytes || !strings.HasPrefix(value, "/") ||
		strings.HasPrefix(value, "//") || strings.ContainsAny(value, "\\\x00\r\n\t") {
		return ""
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || parsed.User != nil ||
		strings.HasPrefix(parsed.Path, "/auth/") || parsed.Path == apiRoot || strings.HasPrefix(parsed.Path, apiRoot+"/") {
		return ""
	}
	return value
}

// withSignInReturnPlace is the sign-in's return address with its place.
func withSignInReturnPlace(destination *url.URL, place string) {
	if place = signInReturnPlace(place); place == "" {
		return
	}
	query := destination.Query()
	query.Set(authProviderPlaceParam, place)
	destination.RawQuery = query.Encode()
}

// authProviderFailurePlace is the place a refused sign-in step came from: the
// start's own, or the one its request kept when the provider's return names
// it; "" when neither is known.
func authProviderFailurePlace(app core.App, query url.Values) string {
	if place := signInReturnPlace(query.Get(authProviderPlaceParam)); place != "" {
		return place
	}
	state := strings.TrimSpace(query.Get("state"))
	if len(state) < 40 || len(state) > 128 {
		return ""
	}
	place := ""
	// dropped read: a refusal whose place can't be read goes back without
	// one, and the sign-in after it opens home, as before the place was kept.
	if _, err := queryRow(app.DB().NewQuery(`SELECT [[return_place]] FROM {{leafen_auth_provider_states}}
		WHERE [[state_hash]] = {:stateHash}`).Bind(dbx.Params{"stateHash": hashAuthProviderToken(state)}), &place); err != nil {
		return ""
	}
	return signInReturnPlace(place)
}
