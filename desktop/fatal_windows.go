package main

import "golang.org/x/sys/windows"

// The Microsoft page that offers the WebView2 runtime the window draws with.
const webviewRuntimeURL = "https://developer.microsoft.com/microsoft-edge/webview2/"

// The message box's answer when the person chooses OK.
const messageBoxOK = 1

// reportFatal tells the person why Leafen is closing before it closes. Without
// the WebView2 runtime the window can't open, and the app otherwise ends with
// no window and no word (Windows 11 arm64 with the runtime out of reach,
// 2026-10-02); the person can open the runtime's page from the message.
// No window has said its language yet: the message speaks the system's.
func reportFatal(err error) {
	words := wordsFor("")
	if !webviewRuntimeMissing(err) {
		showMessage(words.say("fatal.windowFailed", "error", err.Error()), windows.MB_OK|windows.MB_ICONERROR)
		return
	}
	if showMessage(words.say("fatal.webviewMissing"), windows.MB_OKCANCEL|windows.MB_ICONWARNING) == messageBoxOK {
		_ = windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(webviewRuntimeURL), nil, nil, windows.SW_SHOWNORMAL)
	}
}

func showMessage(message string, flags uint32) int32 {
	choice, _ := windows.MessageBox(0, windows.StringToUTF16Ptr(message), windows.StringToUTF16Ptr("Leafen"), flags|windows.MB_SETFOREGROUND)
	return choice
}
