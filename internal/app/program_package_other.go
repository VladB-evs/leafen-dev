//go:build !windows

package app

// runsFromPackage: only a Windows program runs from an installed package
// whose programs no path reaches (program_package_windows.go).
func runsFromPackage() bool { return false }
