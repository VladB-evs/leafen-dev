package main

import (
	"errors"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"leafen.org/leafen/internal/app"
)

// LocalBrowser is the app's "Open in a browser": this computer's browser
// opens the app's own server at its
// address here, on the page of a one-time device code the window made,
// which signs that browser in as a device of the window's account.
type LocalBrowser struct {
	local *localServer
}

// OpenDevicePage opens the app's own server's page for a device code in the
// system's browser, going on at next, the page the window shows. Only such
// a page opens: what a code looks like is the server's own rule
// (app.DeviceCodePage).
func (browser *LocalBrowser) OpenDevicePage(code, next string) error {
	page, ok := app.DeviceCodePage(code, next)
	if !ok {
		return errors.New("only a device code's page opens")
	}
	_, err, address, _ := browser.local.current()
	if err != nil || address == "" {
		return errors.New("Leafen's own server isn't running")
	}
	return application.Get().Browser.OpenURL(strings.TrimSuffix(address, "/") + page)
}
