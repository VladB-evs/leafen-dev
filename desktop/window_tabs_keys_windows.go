//go:build windows

package main

// keysLeftOnStrip says the frame's strip held the keys as its window last
// went behind — minimized, or another window in front — and no page has
// taken them as it comes forward (a press on a page that brought it forward
// gives them to that page), so they go back to the part that had them, as
// Notion's tab bar's button keeps them (its Windows app: a held "앞으로" had
// them again, a letter ringing it).
func keysLeftOnStrip(frame *tabFrame) bool {
	hwnd := hwndOf(frame.window)
	chrome := frameChromes[hwnd]
	view := viewWithKeys(hwnd)
	return chrome != nil && chrome.stripKeys && (view == 0 || isStripView(hwnd, view))
}
