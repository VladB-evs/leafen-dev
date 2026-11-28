package app

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// databaseQueryAsAsked reads a query sent to the database query route as the
// one asking means it: an app's names as it wrote them
// (app_platform_data_names.go), and, when it names no time zone, its days —
// "today", "this week", a day's bounds — on the asker's clock
// (person_clock.go) rather than UTC's: an agent asking through leafen_call at
// 03:00 in Seoul for today's rows was given yesterday's (2026-11-26). The
// screen names its viewer's zone; an installed app's token names its own or
// reads UTC, as the app's data runner does.
func databaseQueryAsAsked(event *core.RequestEvent, userID string, input *databaseQueryRequest) error {
	if err := appQueryInMadeNames(event.App, event.Get(userKeyAuthorityKey), input); err != nil {
		return err
	}
	if strings.TrimSpace(input.TimeZone) == "" && !appTokenCall(event) {
		input.TimeZone = personLocation(event.App, userID).String()
	}
	return nil
}

// databaseQuerySourcePageAsAsked reads the query as its asker means it, then
// the page whose source's rows it reads (databaseQuerySourcePage).
func databaseQuerySourcePageAsAsked(event *core.RequestEvent, userID, pageID string, input *databaseQueryRequest) (string, error) {
	if err := databaseQueryAsAsked(event, userID, input); err != nil {
		return "", err
	}
	return databaseQuerySourcePage(event.App, userID, pageID, *input)
}
