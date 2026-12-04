//go:build windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// stripEdge is how far down the window's top its resizing edge reaches over
// the strip, in the strip's CSS pixels — the system's resizing border, 8 at
// every scale (tab_strip_edge.js; the strip leaves it out while the window
// is maximized or full screen).
func stripEdge(window *application.WebviewWindow) float64 {
	hwnd := hwndOf(window)
	if hwnd == 0 {
		return 0
	}
	return float64(resizeBorder(hwnd)) / dpiScale(hwnd) / desktopTabs.zoomFactor()
}
