package app

import (
	"os"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// The trusted sponsor list (or the one bundled with the release), each
// sponsor by name, logo and one-line slogan, with its share and Leafen's own
// slot among them, handed on in the runtime settings for the home's sponsors
// row to come; no screen shows the list now (the in-app credit — the
// loading screen's line, the workspace menu's row and the sign-in draw —
// was taken out). A list's sponsors stand for 45 days from its issue: after
// that only Leafen's slot stays, so a company that stopped sponsoring
// doesn't stay on a server that no longer updates. A sponsor's link goes
// through Leafen's site, which sends it on to the sponsor, so a sponsor's
// site that turns bad is switched off at once on every server.
//
// Whether this server shows Leafen's thanks at all is one decision,
// sponsorCreditShown: the administrator's switch in Settings › Server ›
// Updates (the server settings' sponsor_credit_enabled, on by default, so
// a desktop app's owner can turn it off too), overridden by
// LEAFEN_SPONSOR_CREDIT=off for the whole deployment, which the switch then
// shows as off and locked. Off, the runtime settings carry no sponsors, and
// with that the workspace menu's GitHub line goes for everyone
// (web/src/lib/sponsorCredit.ts) — for a company's own workspace that names
// no one else. The administrators' settings, read on the web, through the
// API or by an agent's call, carry the same decision.

const (
	sponsorCreditEnv = "LEAFEN_SPONSOR_CREDIT"
	// sponsorCreditGoAddress is where a sponsor's credit links, the
	// sponsor's id after it.
	sponsorCreditGoAddress = "https://leafen.org/go/"
	sponsorListStands      = 45 * 24 * time.Hour
)

func sponsorCreditDisabledByEnvironment() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv(sponsorCreditEnv)), "off")
}

// sponsorCreditShown is the one decision every place that draws or returns
// the credit follows. Settings that can't be read show none, so a credit an
// administrator turned off doesn't come back on a failed read.
func sponsorCreditShown(settings storedAdministratorSettings, loaded bool) bool {
	return loaded && settings.SponsorCreditEnabled && !sponsorCreditDisabledByEnvironment()
}

// projectAdministratorSponsorCreditSettings gives the switch as saved and
// whether the deployment's setting overrides it, as the daily check's does:
// shown is enabled and not environmentDisabled. The saved value stays the
// administrator's while the override holds, so a save of the page then
// doesn't turn it off for good.
func projectAdministratorSponsorCreditSettings(settings storedAdministratorSettings) administratorSponsorCreditSettings {
	return administratorSponsorCreditSettings{
		Enabled: settings.SponsorCreditEnabled, EnvironmentDisabled: sponsorCreditDisabledByEnvironment(),
	}
}

// publicRuntimeSponsorCredits lists the sponsors with each one's share; the
// shares add up to one. Empty where sponsorCreditShown says no.
func publicRuntimeSponsorCredits(app core.App, settings storedAdministratorSettings, loaded bool) []publicRuntimeSponsorCredit {
	if !sponsorCreditShown(settings, loaded) {
		return []publicRuntimeSponsorCredit{}
	}
	return sponsorCreditsOf(currentSponsorList(app), time.Now())
}

func sponsorCreditsOf(list sponsorList, now time.Time) []publicRuntimeSponsorCredit {
	issued, err := time.Parse(time.RFC3339, list.IssuedAt)
	if err != nil || now.Sub(issued) > sponsorListStands {
		return []publicRuntimeSponsorCredit{{Kind: "house", URL: list.House.URL, Weight: 1}}
	}
	credits := []publicRuntimeSponsorCredit{{
		Kind: "house", URL: list.House.URL, Weight: float64(list.House.Share) / releaseShareWhole,
	}}
	for _, sponsor := range list.Sponsors {
		credit := publicRuntimeSponsorCredit{
			Kind: "sponsor", Name: sponsor.Name, URL: sponsorCreditGoAddress + sponsor.ID, Logo: sponsor.Logo,
			Weight: float64(sponsor.Share) / releaseShareWhole,
		}
		if sponsor.Slogan != nil {
			credit.Slogan = sponsor.Slogan.Text
		}
		credits = append(credits, credit)
	}
	return credits
}
