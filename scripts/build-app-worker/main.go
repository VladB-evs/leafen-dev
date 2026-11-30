// Command build-app-worker builds one of Leafen's own app workers as
// `leafen app build` builds an app's (internal/appbuild), and prints the Go
// release it used. These workers name their release in go.mod, so that their
// committed wasm is the same wherever it is built
// (scripts/build-builtin-apps.mjs).
//
//	go run ./scripts/build-app-worker <worker source folder> <wasm file>
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"leafen.org/leafen/internal/appbuild"
)

func main() {
	if err := build(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func build(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: build-app-worker <worker source folder> <wasm file>")
	}
	source := args[0]
	goMod, err := os.ReadFile(filepath.Join(source, "go.mod"))
	if err != nil {
		return err
	}
	release := appbuild.Toolchain(goMod)
	if release == "" {
		return fmt.Errorf("%s/go.mod names no Go release to build the worker with (go 1.x.y or a toolchain line)", source)
	}
	target, err := filepath.Abs(args[1])
	if err != nil {
		return err
	}
	if err := appbuild.Build(source, target, release, os.Stderr); err != nil {
		return fmt.Errorf("building the worker in %s with %s: %w", source, release, err)
	}
	fmt.Println(release)
	return nil
}
