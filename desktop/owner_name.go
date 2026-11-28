package main

import (
	"os/user"
	"regexp"
	"strings"
)

// placeholderUserNames are the names a system gives an account that are
// no one's: a phone's (an iPhone's "mobile", whose full name is "Mobile
// User"; Android's "u0_a123") and an administrator's.
var placeholderUserNames = regexp.MustCompile(`(?i)^(admin|administrator|root|user|owner|guest|mobile|mobile user|leafen|u\d+_a\d+)$`)

// ownerName is the name the first setup suggests in the app's window: the
// person's name on this device, when it has one that is theirs. The window
// suggests a friendly one otherwise.
func ownerName() string {
	current, err := user.Current()
	if err != nil {
		return ""
	}
	return ownerNameOf(current.Name, current.Username)
}

// ownerNameOf is the one rule that turns this device's account into a
// person's name: their full name first, as the system knows it; else the
// account's own name without where the account lives. Windows names an
// account by its computer or domain ("DESKTOP-4F7K2QX\alex",
// "CONTOSO\alex") and a work or school account may come as a sign-in name
// ("alex@contoso.com"): the name is the part after the last backslash and
// before the "@", so other people never see the computer's or the
// organization's name beside the person's. A name the system gives an
// account that is no one's counts as none, judged after that.
func ownerNameOf(fullName, account string) string {
	account = strings.TrimSpace(account)
	if at := strings.LastIndexByte(account, '\\'); at >= 0 {
		account = account[at+1:]
	}
	if at := strings.IndexByte(account, '@'); at >= 0 {
		account = account[:at]
	}
	for _, name := range []string{fullName, account} {
		if name = strings.TrimSpace(name); name != "" && !placeholderUserNames.MatchString(name) {
			return name
		}
	}
	return ""
}
