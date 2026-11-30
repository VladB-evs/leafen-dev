//go:build windows

package main

import "golang.org/x/sys/windows"

// systemLanguage is Windows' first display language ("ko-KR"), "" for none.
func systemLanguage() string {
	if languages, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME); err == nil && len(languages) > 0 {
		return languages[0]
	}
	return ""
}
