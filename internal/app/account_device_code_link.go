package app

import (
	"net/url"
	"strings"
)

// DeviceCodePage is the page, on this server, of a device code it gave: the
// page the app's window opens in this computer's browser at its own
// server's address (desktop/local_browser.go), which signs that browser in
// as a device of the code's account, going on at next there. The code is
// read as the server reads one (normalizeDeviceCode) and written as the
// server shows it, so the app and the server can't differ on what a code
// looks like again — the app's own pattern stayed at eight letters and
// digits when codes became twelve digits, and it opened no code's page.
// Anything else is no code's page (false).
//
// next is the page the window shows, a path on the same server, carried as
// a sign-in carried to another address of the server is
// (web/src/components/auth/initialAuthEntry.ts): a browser already logged
// in to the code's account goes straight there and the code ends unused
// (account_device_code_retire.go). A next that isn't such a path is left
// out, and the browser opens at the start page.
func DeviceCodePage(code, next string) (string, bool) {
	normalized, ok := normalizeDeviceCode(code)
	if !ok {
		return "", false
	}
	page := deviceCodePagePath + deviceCodeShown(normalized)
	if strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") && !strings.HasPrefix(next, `/\`) {
		page += "?next=" + url.QueryEscape(next)
	}
	return page, true
}
