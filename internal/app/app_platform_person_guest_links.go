//go:build !leafen_noapps

package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A person's own key — their agent — makes, lists and turns off their guest
// links to an app's guest rooms. On the screen they make one inside the app,
// with the app's token (app_platform_guests.go). A link opens the app to
// anyone who has it, so making one asks the person, as a page's guest invite
// link does; turning one off asks no one, as a page's doesn't.

// makeMyAppGuestLinkRoute makes a guest link for the person's key.
func makeMyAppGuestLinkRoute(event *core.RequestEvent) error {
	authority, ok := appGuestLinkKey(event)
	if !ok {
		return nil
	}
	usable, ok, failure := appUsableForPersonKey(event, authority, errorCodeAppGuestRefused)
	if !ok {
		return failure
	}
	input := appGuestLinkInput{}
	if err := json.NewDecoder(io.LimitReader(event.Request.Body, appPlatformInputMaxBytes)).Decode(&input); err != nil {
		return apiError(event, http.StatusBadRequest, errorCodeAppGuestRefused,
			refusalMessage("Name a room and how many minutes the link lasts.", bodyRefusalReason("guest link request", err)))
	}
	origin, err := outwardServerOrigin(event.Request)
	if err != nil {
		return appPlatformFailure(event, err)
	}
	made := appGuestLinkMade{}
	makeLink := func(txApp core.App) (err error) {
		made, err = makeAppGuestLink(txApp, usable.Install, usable.Manifest, usable.TenancyKey, authority.OwnerID, input.Room, input.Minutes, origin)
		return err
	}
	// The person is asked only for a link that would be made.
	if err = rehearseBeforeAsking(event, makeLink); err == nil {
		if asked, askErr := askBeforeActing(event); asked {
			return askErr
		}
		err = makeLink(event.App)
	}
	if errors.Is(err, errAppGuestRefused) {
		return apiError(event, http.StatusForbidden, errorCodeAppGuestRefused,
			refusalMessage("The guest link can't be made.", refusalReason(err)))
	}
	if err != nil {
		return appPlatformFailure(event, err)
	}
	event.Response.Header().Set("Cache-Control", "no-store")
	return event.JSON(http.StatusOK, made)
}

// myAppGuestLinksRoute lists the person's own guest links to an app that are
// still open.
func myAppGuestLinksRoute(event *core.RequestEvent) error {
	authority, ok := appGuestLinkKey(event)
	if !ok {
		return nil
	}
	installID := event.Request.PathValue("installId")
	if handled, failure := refuseUnchosenApp(event, authority.ConnectionID, installID); handled {
		return failure
	}
	after, err := decodeTimeIDCursor(event.Request.URL.Query().Get("cursor"))
	if err != nil {
		return apiError(event, http.StatusBadRequest, errorCodeInvalidInput, "Give the nextCursor of the last list, or none to start.")
	}
	links, next, err := loadAppGuestLinksMadeBy(event.App, installID, authority.OwnerID, after)
	if err != nil {
		return appPlatformFailure(event, err)
	}
	return event.JSON(http.StatusOK, appGuestLinksWindow{Links: links, NextCursor: next})
}

// revokeMyAppGuestLinkRoute turns off a guest link the person made — no one
// comes in by it after, and its guests are let out — and answers with those
// still open.
func revokeMyAppGuestLinkRoute(event *core.RequestEvent) error {
	authority, ok := appGuestLinkKey(event)
	if !ok {
		return nil
	}
	installID, linkID := event.Request.PathValue("installId"), event.Request.PathValue("linkId")
	if handled, failure := refuseUnchosenApp(event, authority.ConnectionID, installID); handled {
		return failure
	}
	install, err := loadAppInstall(event.App, installID)
	if storageFailure(err) {
		return appPlatformFailure(event, err)
	}
	made := 0
	if err == nil {
		if err := event.App.DB().NewQuery(`SELECT COUNT(*) FROM {{leafen_app_guest_links}}
			WHERE [[id]] = {:id} AND [[install_id]] = {:install} AND [[created_by]] = {:person} AND [[revoked_at]] = 0`).
			Bind(dbx.Params{"id": linkID, "install": installID, "person": authority.OwnerID}).Row(&made); err != nil {
			return appPlatformFailure(event, err)
		}
	}
	if made == 0 {
		return apiError(event, http.StatusNotFound, errorCodeAppGuestRefused,
			"No open guest link of yours to this app has that ID; an administrator turns off another person's.")
	}
	if err := event.App.RunInTransaction(func(tx core.App) error {
		if _, err := tx.DB().NewQuery(`UPDATE {{leafen_app_guest_links}} SET [[revoked_at]] = {:now}
			WHERE [[id]] = {:id} AND [[revoked_at]] = 0`).
			Bind(dbx.Params{"now": time.Now().UnixMilli(), "id": linkID}).Execute(); err != nil {
			return err
		}
		return recordAppAudit(tx, install, "guest-link-revoke", authority.OwnerID, map[string]any{"link": linkID})
	}); err != nil {
		return appPlatformFailure(event, err)
	}
	endAppGuests(install.ID, linkID)
	appRoomRegistry.closeGuests(install.ID, linkID)
	return myAppGuestLinksRoute(event)
}

// appGuestLinkKey is the person's own key that calls; it answers a call made
// any other way.
func appGuestLinkKey(event *core.RequestEvent) (userKeyAuthority, bool) {
	authority, keyed := userKeyOf(event)
	if !keyed || authority.AppInstallID != "" {
		// dropped write: the refusal is the answer
		_ = apiError(event, http.StatusForbidden, errorCodeUserKeyClosed, "A connection's key does this; on the screen, open the app.")
		return userKeyAuthority{}, false
	}
	return authority, true
}
