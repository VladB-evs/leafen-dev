//go:build darwin && !ios

package main

/*
#cgo LDFLAGS: -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>

// The first of the person's preferred languages, as System Settings lists
// them, into out; 0 when there is none.
static int leafenSystemLanguage(char *out, int size) {
	CFArrayRef languages = CFLocaleCopyPreferredLanguages();
	if (languages == NULL) return 0;
	int ok = 0;
	if (CFArrayGetCount(languages) > 0) {
		CFStringRef first = (CFStringRef)CFArrayGetValueAtIndex(languages, 0);
		ok = CFStringGetCString(first, out, size, kCFStringEncodingUTF8) ? 1 : 0;
	}
	CFRelease(languages);
	return ok;
}
*/
import "C"

import "unsafe"

// systemLanguage is the Mac's first preferred language ("ko-KR"), "" for none.
func systemLanguage() string {
	buffer := make([]byte, 64)
	if C.leafenSystemLanguage((*C.char)(unsafe.Pointer(&buffer[0])), C.int(len(buffer))) == 0 {
		return ""
	}
	return C.GoString((*C.char)(unsafe.Pointer(&buffer[0])))
}
