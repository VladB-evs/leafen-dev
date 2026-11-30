//go:build !ios && !android

package main

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// chooseSavePath asks where the file goes with the system's save dialog, ""
// when the person closed it without choosing.
func chooseSavePath(name string) (string, error) {
	return chosenPath(application.Get().Dialog.SaveFile().
		SetFilename(name).
		CanCreateDirectories(true).
		PromptForSingleSelection())
}

// finishSave has nothing more to do: the file is where the person chose.
func finishSave(string) error { return nil }

// chooseFolder asks for a folder with the system's open dialog, "" when the
// person closed it without choosing.
func chooseFolder(title string) (string, error) {
	return chosenPath(application.Get().Dialog.OpenFile().
		SetTitle(title).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true).
		PromptForSingleSelection())
}

// chosenPath is a file dialog's answer: Windows' dialogs say a closed one as
// an error (Wails v3.1.0's "cancelled by user", which it keeps unexported),
// which is no failure but nothing chosen, as the Mac's dialogs say it.
func chosenPath(path string, err error) (string, error) {
	if err != nil && strings.HasPrefix(err.Error(), "cancelled") {
		return "", nil
	}
	return path, err
}
