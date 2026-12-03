//go:build darwin && !ios

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// On the Mac a key of the menu bar reaches the menu bar from the strip by
// itself — WebKit hands on what its page leaves — and the frame's own keys
// (tabKeyBindings) are taken before the page: the strip leaves the menu
// bar's keys alone (stripMenuKeys) and passes on the rest, which the shown
// page answers as the keys it was pressed with (desktopTabPage.ts).

// stripKeyEvent gives the shown page a key pressed on the strip.
const stripKeyEvent = "leafen:strip-key"

// menuBarKeys are the menu bar's items' keys as Wails names them ("Cmd+T",
// "Cmd+Option+I"), kept as the menu bar is set (showMenu), on the main thread.
var menuBarKeys []string

// stripShortcut gives the page the keys and the key pressed on the strip.
func (t *windowTabs) stripShortcut(frame *tabFrame, press stripKeyPress) {
	tab := frame.active
	if tab == nil || tab.window == nil {
		return
	}
	focusTabView(frame, tab)
	tab.window.EmitEvent(stripKeyEvent, map[string]any{"window": tab.window.Name(), "key": press.Key, "code": press.Code,
		"keyCode": press.KeyCode, "ctrl": press.Ctrl, "alt": press.Alt, "shift": press.Shift, "meta": press.Meta})
}

// stripMenuKeys are the keys the strip leaves to the menu bar.
func stripMenuKeys() []string { return menuBarKeys }

// keepMenuBarKeys keeps every key the menu bar's items have, its submenus' too.
func keepMenuBarKeys(menu *application.Menu) {
	var keys []string
	var walk func(*application.Menu)
	walk = func(menu *application.Menu) {
		for index := 0; menu != nil; index++ {
			item := menu.ItemAt(index)
			if item == nil {
				return
			}
			if key := item.GetAccelerator(); key != "" {
				keys = append(keys, key)
			}
			walk(item.GetSubmenu())
		}
	}
	walk(menu)
	menuBarKeys = keys
}
