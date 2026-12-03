//go:build (darwin && !ios) || windows

package main

// menuEntry is an item of a menu the app shows itself — the Windows app's
// own (app_menu_windows.go): its words and keys, whether it is off, a
// submenu or a line between items; do runs as it is pressed. presses: do
// presses its keys in the page itself (undo, copy …), so its keys pressed
// on the strip go to the page as they are (window_tabs_strip_shortcuts_windows.go).
type menuEntry struct {
	label     string
	keys      string
	off       bool
	separator bool
	presses   bool
	sub       []menuEntry
	do        func()
}
