//go:build (darwin && !ios) || windows

package main

import "strings"

// The keys the app's menus give what the strip's buttons do too, which the
// strip's tips name under each button's name as Notion's tab bar does
// (tabWords): written once, for the menus and the tips.
const (
	sidebarKeys = "CmdOrCtrl+\\"
	backKeys    = "CmdOrCtrl+["
	forwardKeys = "CmdOrCtrl+]"
	newTabKeys  = "CmdOrCtrl+T"
)

// keysText writes keys as the system's menus show them: Ctrl+T on Windows,
// ⌘T on a Mac.
func keysText(keys string) string {
	if stripPlatform == "windows" {
		return strings.ReplaceAll(keys, "CmdOrCtrl", "Ctrl")
	}
	return strings.NewReplacer("CmdOrCtrl+", "⌘", "Ctrl+", "⌃", "Shift+", "⇧", "Alt+", "⌥").Replace(keys)
}
