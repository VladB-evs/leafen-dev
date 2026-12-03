//go:build windows

package app

import (
	"sync"
	"syscall"
	"unsafe"
)

const packageNameTooShort = 122 // ERROR_INSUFFICIENT_BUFFER

// runsFromPackage says whether this program runs from an installed package
// (the Microsoft Store's app): only a packaged process has a package name to
// give.
var runsFromPackage = sync.OnceValue(func() bool {
	var length uint32
	result, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentPackageFullName").
		Call(uintptr(unsafe.Pointer(&length)), 0)
	return result == packageNameTooShort
})
