//go:build (darwin && !ios) || windows

package main

import (
	"context"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The strip's tab bar goes away with the shown page's top bar while one
// writes in the page, and comes back with it, as Notion 7.44.1's tab bar
// (its Windows app, measured by pictures 2026-12-04 with its sidebar open
// and folded): the page puts its chrome away at a key and back as the
// pointer moves (web lib/typingFade.ts) and tells the app each time
// (web lib/desktopTabPage.ts), and the app tells its window's strip while
// that page shows (tab_strip_typing.js). The pointer moving on the strip's
// tabs or buttons brings the strip back by itself, the page's top bar only
// if the pointer is somewhere else than where the page saw it last
// (tab_strip_pointer.js).

// Typing takes whether a tab's page has its chrome away for writing now,
// and when it said so (at, a time of its page's that only grows, a page
// loaded later saying later): calls that pass each other on the way are
// taken in the order the page made them.
func (*WindowTabs) Typing(ctx context.Context, typing bool, at float64) {
	caller, _ := ctx.Value(application.WindowKey).(application.Window)
	if caller == nil {
		return
	}
	onMain(func() {
		frame, tab := desktopTabs.frameOf(caller)
		if frame == nil || tab == nil || tab.window == nil || tab.window.ID() != caller.ID() || at < tab.typedAt {
			return
		}
		tab.typedAt = at
		if tab.typing == typing {
			return
		}
		tab.typing = typing
		if tab == frame.active {
			typeStrip(frame)
		}
	})
}

// typeStrip tells the frame's strip whether its shown tab's page has its
// chrome away for writing, without drawing the strip again: what the
// pointer rests on keeps its card or tip as it was.
func typeStrip(frame *tabFrame) {
	if !frame.adopted || frame.window == nil {
		return
	}
	typing := frame.active != nil && frame.active.typing
	frame.window.ExecJS("window.leafenStripTyping&&leafenStripTyping(" + strconv.FormatBool(typing) + ")")
	// The tab bar's line under the window's buttons too (Windows).
	fadeCaptionLine(frame.window, typing)
}

// untypeStrip brings back the frame's strip, away for writing in its shown
// page, as the pointer moves on its tabs or buttons, whether or not the
// page's top bar comes back with it: Notion's tab bar then stays through
// the next keys, till its page has put its chrome away again after it came
// back (its Windows app, measured by pictures 2026-12-04).
func untypeStrip(frame *tabFrame) {
	if tab := frame.active; tab != nil && tab.typing {
		tab.typing = false
		typeStrip(frame)
	}
}
