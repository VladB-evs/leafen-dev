//go:build (darwin && !ios) || windows

package main

// A shortcut pressed while the frame's strip holds the keys (tab_strip_keys.js)
// is the shown page's, as Notion 7.44.1's tab bar hands it on (its Windows
// app, 2026-12-03): a key the app menu answers in place — the sidebar, back
// and forward, a page's link or name, the zoom — is done as the menu does it,
// the strip keeping the keys (Ctrl+\ folded the page's sidebar, the strip's
// button keeping them, twice); any other key goes to the page, which takes
// the keys with it (Ctrl+A chose the caret's line and the page took them).
// How the page is given the key is each system's (window_tabs_strip
// _shortcuts_windows.go, _darwin.go). Tab, Enter and the arrows stay the
// strip's own.

// stripKeyPress is a key pressed on the strip, as its keydown told it.
type stripKeyPress struct {
	Key     string `json:"key"`
	Code    string `json:"code"`
	KeyCode int    `json:"keyCode"`
	Ctrl    bool   `json:"ctrl"`
	Alt     bool   `json:"alt"`
	Shift   bool   `json:"shift"`
	Meta    bool   `json:"meta"`
}

// selectTabByKey shows a tab Enter or Space pressed on the strip, the keys
// staying on its tab there (Notion's: the tab shown, its tab keeping them).
func (t *windowTabs) selectTabByKey(frame *tabFrame, tab *appTab) {
	frame.keysOnStrip = true
	defer func() { frame.keysOnStrip = false }()
	t.selectTab(frame, tab)
}
